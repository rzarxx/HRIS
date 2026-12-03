package id.albahjah.hris.data

import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import retrofit2.HttpException
import java.io.IOException

/** Kegagalan API yang sudah diterjemahkan untuk ditampilkan ke Pejuang. */
class ApiError(
    val code: String,
    message: String,
    val requestId: String? = null,
    /** Pesan per kolom dari VALIDATION_FAILED, untuk ditampilkan di bawah kolomnya. */
    val fields: Map<String, String> = emptyMap(),
) : Exception(message)

/** Pesan untuk kode error yang perlu penjelasan lebih dari pesan server (MASTER.md §7.4). */
private val friendly = mapOf(
    "DEVICE_PENDING_APPROVAL" to "HP ini belum disetujui. Verifikasi wajah dari Beranda, atau tunggu persetujuan SDM.",
    "AUTH_ACCOUNT_LOCKED" to "Akun terkunci sementara karena salah kata sandi. Tunggu 15 menit, atau atur ulang lewat Lupa kata sandi.",
    "FACE_MISMATCH" to "Wajah belum cocok dengan data terdaftar. Ulangi dengan cahaya cukup dan wajah menghadap kamera.",
    "VERIFY_BLOCKED" to "Verifikasi belum dapat dilakukan dari HP ini. Silakan hubungi SDM.",
    "DEVICE_REVOKED" to "HP ini sudah tidak terdaftar. Silakan hubungi SDM.",
    "DEVICE_NOT_REGISTERED" to "HP ini belum terdaftar. Keluar lalu masuk lagi.",
    "AUTH_TOKEN_INVALID" to "Sesi berakhir. Silakan masuk lagi.",
    "FACE_SERVICE_UNAVAILABLE" to "Verifikasi wajah di server sedang tidak tersedia. Coba lagi nanti.",
    "ATTENDANCE_BLOCKED" to "Presensi belum dapat dicatat. Silakan hubungi SDM bila hal ini terus terjadi.",
    "APPROVAL_SELF_FORBIDDEN" to "Pengajuan Anda sendiri ditindaklanjuti oleh atasan atau SDM.",
    "APPROVAL_NOT_YOUR_TURN" to "Belum giliran Anda. Langkah sebelumnya belum diproses.",
    "READ_TOO_SOON" to "Baca dulu isinya. Tombol Sudah baca aktif setelah hitung mundur selesai.",
    "REQUEST_NOT_PENDING" to "Pengajuan ini sudah diproses atau dibatalkan. Muat ulang untuk melihat statusnya.",
)

fun Throwable.toApiError(): ApiError = when (this) {
    is ApiError -> this
    is HttpException -> {
        val body = try {
            response()?.errorBody()?.string()
        } catch (e: IOException) {
            null
        }
        body?.let { errorFromBody(it) } ?: ApiError("HTTP_${code()}", "Server menjawab ${code()}. Coba lagi nanti.")
    }
    is IOException -> ApiError("NETWORK", "Belum terhubung ke server. Silakan periksa koneksi internet.")
    else -> ApiError("UNKNOWN", message ?: "Mohon maaf, terjadi kendala. Silakan coba lagi.")
}

/**
 * Menerjemahkan body error server. Pesan per field (VALIDATION_FAILED) ikut ditampilkan, karena
 * pesan umumnya ("Periksa kembali isian form.") tidak menjelaskan apa yang salah.
 */
fun errorFromBody(body: String): ApiError? {
    val error = runCatching { apiJson.decodeFromString(ErrorEnvelope.serializer(), body).error }.getOrNull() ?: return null
    val byField = (error.details?.get("fields") as? JsonObject)
        ?.mapNotNull { (key, value) -> (value as? JsonPrimitive)?.takeIf { it.isString }?.let { key to it.content } }
        ?.toMap()
        .orEmpty()
    val fields = byField.values.toList()
    val base = friendly[error.code] ?: error.message
    val message = when {
        fields.isNotEmpty() -> fields.joinToString("\n")
        error.code == "INTERNAL_ERROR" && error.requestId != null -> "$base (kode: ${error.requestId})"
        else -> base
    }
    return ApiError(error.code, message, error.requestId, byField)
}
