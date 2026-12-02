package id.albahjah.hris.location

import id.albahjah.hris.data.GeoPoint
import id.albahjah.hris.data.PlaceOffice
import id.albahjah.hris.data.TodayPlace
import kotlin.math.asin
import kotlin.math.cos
import kotlin.math.pow
import kotlin.math.roundToInt
import kotlin.math.sin
import kotlin.math.sqrt

/**
 * Keadaan area kantor di kartu shift Beranda (D76). Dihitung di HP dari lokasi kantor yang dikirim server,
 * hanya sebagai tanda awal; server tetap memeriksa ulang saat presensi.
 */
sealed interface AreaStatus {
    data object Checking : AreaStatus
    data object NoPermission : AreaStatus
    data object Unavailable : AreaStatus
    /** WFA: bebas lokasi hari ini. */
    data object Anywhere : AreaStatus
    data class Inside(val office: String) : AreaStatus
    /** Di luar area; [fieldAllowed] bila pengaturan kerja mengizinkan dinas luar. */
    data class Outside(val office: String, val distanceM: Int, val fieldAllowed: Boolean) : AreaStatus
}

private const val EARTH_RADIUS_M = 6_371_000.0

/** Jarak dua titik di permukaan bumi dalam meter (haversine). */
fun distanceM(aLat: Double, aLon: Double, bLat: Double, bLon: Double): Double {
    val dLat = Math.toRadians(bLat - aLat)
    val dLon = Math.toRadians(bLon - aLon)
    val h = sin(dLat / 2).pow(2) + cos(Math.toRadians(aLat)) * cos(Math.toRadians(bLat)) * sin(dLon / 2).pow(2)
    return 2 * EARTH_RADIUS_M * asin(sqrt(h))
}

/** Ray casting, sama dengan pemeriksaan server untuk area poligon. */
private fun insidePolygon(polygon: List<GeoPoint>, lat: Double, lon: Double): Boolean {
    var inside = false
    var j = polygon.size - 1
    for (i in polygon.indices) {
        val a = polygon[i]
        val b = polygon[j]
        if ((a.latitude > lat) != (b.latitude > lat) &&
            lon < (b.longitude - a.longitude) * (lat - a.latitude) / (b.latitude - a.latitude) + a.longitude
        ) {
            inside = !inside
        }
        j = i
    }
    return inside
}

private fun PlaceOffice.contains(lat: Double, lon: Double): Boolean =
    if (polygon.size >= 3) insidePolygon(polygon, lat, lon) else distanceM(latitude, longitude, lat, lon) <= radiusM

/** Jarak ke tepi area (0 bila di dalam); untuk poligon memakai titik pusat lokasi dikurangi radius. */
private fun PlaceOffice.edgeDistance(lat: Double, lon: Double): Int =
    (distanceM(latitude, longitude, lat, lon) - radiusM).coerceAtLeast(0.0).roundToInt()

/** Status area dari tempat kerja hari ini dan posisi terakhir; null bila tidak perlu ditampilkan. */
fun areaStatus(place: TodayPlace?, latitude: Double, longitude: Double): AreaStatus? {
    if (place == null) return null
    if (place.mode == "wfa") return AreaStatus.Anywhere
    if (place.locations.isEmpty()) return null
    place.locations.firstOrNull { it.contains(latitude, longitude) }?.let { return AreaStatus.Inside(it.name) }
    val nearest = place.locations.minBy { it.edgeDistance(latitude, longitude) }
    return AreaStatus.Outside(nearest.name, nearest.edgeDistance(latitude, longitude), fieldAllowed = place.mode == "field")
}
