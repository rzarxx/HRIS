package id.albahjah.hris.ui

import id.albahjah.hris.location.AreaStatus
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import android.os.Build
import android.view.HapticFeedbackConstants
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.ripple
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import id.albahjah.hris.BuildConfig
import id.albahjah.hris.data.AppNotification
import id.albahjah.hris.data.AppVersion
import id.albahjah.hris.data.AttendanceRecord
import id.albahjah.hris.data.Me
import id.albahjah.hris.data.MyAnnouncement
import id.albahjah.hris.data.PURPOSE_CLOCK_IN
import id.albahjah.hris.data.PURPOSE_CLOCK_OUT
import id.albahjah.hris.data.PURPOSE_DEVICE_VERIFY
import id.albahjah.hris.data.PURPOSE_FACE_ENROLL
import id.albahjah.hris.data.PayslipSummary
import id.albahjah.hris.data.TodayShift
import id.albahjah.hris.data.durationText
import java.time.Duration
import java.time.Instant
import java.time.LocalTime
import java.time.ZoneId
import java.time.ZonedDateTime

/**
 * Beranda (D75, desain A): pita hijau berisi sapaan, kartu jadwal shift dengan tombol Masuk dan Pulang
 * berdampingan, carousel pembaruan (slip terbit, keputusan pengajuan, pengumuman), grid layanan berikon Font Awesome,
 * lalu daftar pengumuman. Muat ulang lewat tarik layar.
 */
@Suppress("UNUSED_PARAMETER")
@Composable
fun HomeContent(
    me: Me,
    today: AttendanceRecord?,
    now: ZonedDateTime,
    refreshing: Boolean,
    crash: String?,
    onCopyCrash: () -> Unit,
    onDismissCrash: () -> Unit,
    onCapture: (String) -> Unit,
    onHistory: () -> Unit,
    onRefresh: () -> Unit,
    onLogout: () -> Unit,
    pendingApprovals: Int = 0,
    onRequests: () -> Unit = {},
    announcements: List<MyAnnouncement> = emptyList(),
    onAnnouncement: (MyAnnouncement) -> Unit = {},
    onAnnouncements: () -> Unit = {},
    onPayslip: () -> Unit = {},
    footer: String? = null,
    offlineSince: Long? = null,
    update: AppVersion? = null,
    onUpdate: () -> Unit = {},
    /** Slip terbaru yang belum dibuka (D68); null bila tidak ada. */
    newPayslip: PayslipSummary? = null,
    unreadPayslips: Int = 0,
    onOpenPayslip: (PayslipSummary) -> Unit = {},
    /** Notifikasi pengajuan yang belum dibaca (D73). */
    notifications: List<AppNotification> = emptyList(),
    onNotification: (AppNotification) -> Unit = {},
    /** Jadwal shift hari ini, untuk kartu shift sebelum presensi masuk (D75). */
    todayShift: TodayShift? = null,
    canApprove: Boolean = false,
    onApprovals: () -> Unit = {},
    onProfile: () -> Unit = {},
    onPersonalData: () -> Unit = {},
    onChildren: () -> Unit = {},
    onChangePassword: () -> Unit = {},
    /** Status area kantor dari posisi terakhir (D76); null bila tidak perlu ditampilkan. */
    area: AreaStatus? = null,
    onRequestLocation: () -> Unit = {},
    /** E-monev terbuka dan belum dikirim (D80): kartu oranye menjadi slide pertama. */
    emonevPending: Boolean = false,
    onEmonev: () -> Unit = {},
) {
    // Pita hijau tua di bawah status bar, jadi ikon status bar dibuat terang.
    StatusBarIcons(dark = false)
    val ready = me.deviceStatus == "approved" && !passwordLocked(me, now)
    val unread = announcements.count { it.readAt == null }

    // Pembaruan untuk carousel, yang paling penting lebih dulu. Slip dan pengajuan tampil sampai dibuka;
    // banner pengumuman sampai berakhir (D73).
    val updates = buildList {
        if (emonevPending) add(StackCard("emonev") {
            UpdateBanner(
                Fa.ClipboardList, EmonevOrange, "E-monev wajib diisi",
                "Nilai rekan kerja Anda secara rahasia. Pengajuan dan slip terbuka lagi setelah dikirim.",
                "Isi sekarang", onEmonev,
            )
        })
        if (update != null) add(StackCard("update:${update.latestName}") {
            UpdateBanner(
                Fa.Mobile, Color(0xFF175CD3), "Versi ${update.latestName} tersedia",
                update.notes.lineSequence().firstOrNull { it.isNotBlank() } ?: "Perbarui aplikasi untuk fitur dan perbaikan terbaru.",
                "Perbarui", onUpdate,
            )
        })
        if (newPayslip != null) add(StackCard("payslip:${newPayslip.id}") {
            UpdateBanner(
                Fa.SackDollar, Hc.BrandDeep, "Ubar ${periodName(newPayslip.year, newPayslip.month)} sudah terbit",
                "Lihat rincian dan unduh slip ubar Anda.", "Lihat slip",
            ) { onOpenPayslip(newPayslip) }
        })
        notifications.forEach { n ->
            add(StackCard("notification:${n.id}") {
                val (icon, color) = notificationLook(n)
                UpdateBanner(icon, color, n.title, n.body.ifBlank { "Ketuk untuk melihat pengajuan." }, "Lihat") { onNotification(n) }
            })
        }
        announcements.filter { it.type == "banner" }.forEach { a ->
            add(StackCard("banner:${a.id}") {
                UpdateBanner(Fa.Bullhorn, Color(0xFF9D174D), a.title, a.body, "Baca") { onAnnouncement(a) }
            })
        }
    }

    // Panduan fitur (D76) menyorot bagian Beranda dan bisa menggulirnya.
    val tour = LocalTourTargets.current
    val scroll = rememberScrollState()
    if (tour != null) tour.scrollBy = { dy -> scroll.animateScrollBy(dy) }
    Column(
        Modifier.fillMaxSize().background(Hc.Canvas).verticalScroll(scroll),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        // Pita hijau berisi sapaan dan lonceng; kartu shift menumpang di bagian bawahnya.
        Box(Modifier.fillMaxWidth().background(Hc.BrandDeep).statusBarsPadding().padding(start = 20.dp, end = 20.dp, top = 14.dp, bottom = 74.dp), contentAlignment = Alignment.TopCenter) {
            Row(ContentWidth.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Avatar(me.fullName, size = 46.dp, photo = LocalMyPhoto.current)
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(1.dp)) {
                    Text("${greeting(now)},", style = figmaText(13, color = Color.White.copy(alpha = 0.82f)))
                    Text(titleCaseName(me.fullName), style = figmaText(18, FontWeight.Bold, Color.White, tracking = -0.2f), maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(
                        listOfNotNull(me.position, me.subdivision.name).joinToString(" · ").ifBlank { "Pejuang Yayasan" },
                        style = figmaText(12, color = Color.White.copy(alpha = 0.72f)), maxLines = 1, overflow = TextOverflow.Ellipsis,
                    )
                }
                val bellCount = updates.size
                // Lencana di luar potongan kotak lonceng agar tidak terpotong.
                Box(Modifier.tourTarget(tour, TourKeys.Bell, corner = 13.dp, pad = 6.dp).semantics(mergeDescendants = true) { contentDescription = if (bellCount > 0) "Pembaruan, $bellCount baru" else "Pembaruan" }) {
                    FaBox(
                        Fa.Bell, Color.White, size = 44.dp, background = Color.White.copy(alpha = 0.14f), border = Color.White.copy(alpha = 0.32f),
                        modifier = Modifier.clip(RoundedCornerShape(13.dp))
                            .clickable(onClickLabel = "Buka pembaruan") { if (notifications.isNotEmpty()) onNotification(notifications.first()) else onAnnouncements() },
                    )
                    if (bellCount > 0) CountPill(bellCount, Modifier.align(Alignment.TopEnd).offset(x = 6.dp, y = (-6).dp))
                }
            }
        }

        Column(
            ContentWidth.fillMaxWidth().offset(y = (-58).dp).padding(horizontal = 16.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Box(Modifier.tourTarget(tour, TourKeys.Shift)) { ShiftCard(me, today, todayShift, now, onCapture, area, onRequestLocation) }

            if (crash != null) CrashNotice(crash, onCopyCrash, onDismissCrash)
            if (offlineSince != null) {
                // Sesi tetap tersimpan saat internet putus (D62); data yang tampil adalah salinan terakhir.
                StatusBanner(
                    Tone.Warning,
                    Icons.Filled.Warning,
                    "Mode offline",
                    "Menampilkan data terakhir ${offlineSinceText(offlineSince, now)}. Presensi dan pengajuan memerlukan internet.",
                ) { BannerAction("Coba lagi", enabled = !refreshing, onClick = onRefresh) }
            }
            when (me.deviceStatus) {
                "approved" -> {}
                // HP baru bisa disetujui sendiri lewat wajah bila wajah sudah terdaftar (D78).
                "pending" -> if (me.faceEnrolled) {
                    StatusBanner(
                        Tone.Warning,
                        HrisIcons.Smartphone,
                        "HP baru belum disetujui",
                        "Verifikasi wajah Anda untuk langsung memakai HP ini, tanpa menunggu SDM. HP lama otomatis dilepas.",
                    ) { BannerAction("Verifikasi wajah", enabled = true, onClick = { onCapture(PURPOSE_DEVICE_VERIFY) }) }
                } else {
                    StatusBanner(Tone.Warning, HrisIcons.Smartphone, "HP menunggu persetujuan", "SDM perlu menyetujui HP ini karena wajah Anda belum terdaftar. Tarik layar ke bawah setelah disetujui.")
                }
                else -> StatusBanner(Tone.Danger, HrisIcons.Smartphone, "HP tidak aktif", "HP ini sudah tidak terdaftar. Silakan hubungi SDM.")
            }
            // Masa tenggang kata sandi awal (D77): semua fitur masih bisa dipakai sampai batasnya.
            if (me.mustChangePassword) {
                StatusBanner(
                    Tone.Warning,
                    Icons.Filled.Lock,
                    me.passwordChangeDueAt?.let { "Ganti kata sandi sebelum ${wibDateTime(it)}" } ?: "Ganti kata sandi dulu",
                    "Anda masih memakai kata sandi awal dari SDM. Lewat dari batas itu, presensi dan fitur lain dikunci sampai kata sandi diganti.",
                ) { BannerAction("Ganti sekarang", enabled = true, onClick = onChangePassword) }
            }
            if (!me.faceEnrolled) {
                StatusBanner(Tone.Info, HrisIcons.FaceScan, "Daftarkan wajah Anda", "Sekali saja, di lokasi kantor, sebelum presensi pertama.") {
                    BannerAction("Daftarkan sekarang", enabled = ready) { onCapture(PURPOSE_FACE_ENROLL) }
                }
            }

            // Carousel pembaruan seperti banner di aplikasi HRIS umumnya; lebih dari satu bisa digeser (D73).
            NotificationStack(updates)

            FigmaCard(Modifier.tourTarget(tour, TourKeys.Services), top = 18.dp, bottom = 18.dp, gap = 16.dp) {
                Text("Layanan", style = figmaText(16, FontWeight.Bold))
                val services = buildList {
                    add(Service(Fa.CalendarDays, Color(0xFF0F766E), "Riwayat presensi", 0, onHistory))
                    add(Service(Fa.ClipboardList, Color(0xFF2563EB), "Cuti dan izin", 0, onRequests))
                    if (canApprove) add(Service(Fa.CircleCheck, Color(0xFFD97706), "Persetujuan", pendingApprovals, onApprovals))
                    add(Service(Fa.SackDollar, Color(0xFF16A34A), "Slip ubar", unreadPayslips, onPayslip))
                    add(Service(Fa.Bullhorn, Color(0xFFDB2777), "Pengumuman", unread, onAnnouncements))
                    if (!canApprove) add(Service(Fa.IdCard, Color(0xFF7C3AED), "Data pribadi", 0, onPersonalData))
                    add(Service(Fa.Child, Color(0xFFEA580C), "Data anak", 0, onChildren))
                    add(Service(Fa.User, Color(0xFF475467), "Profil", 0, onProfile))
                    add(Service(Fa.Lock, Color(0xFF475467), "Kata sandi", 0, onChangePassword))
                }.take(8)
                services.chunked(4).forEach { row ->
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.Top) {
                        row.forEach { ServiceTile(it, Modifier.weight(1f)) }
                        repeat(4 - row.size) { Box(Modifier.weight(1f)) }
                    }
                }
            }

            AnnouncementSection(announcements.filter { it.type != "banner" }, onAnnouncement, onAnnouncements)

            AppFooter(footer, version = BuildConfig.VERSION_NAME)
            Box(Modifier.height((bottomContentSpace(0.dp) - 58.dp).coerceAtLeast(0.dp)))
        }
    }
}

/** Kalimat kartu Beranda (D75): judul, isi, dan nada sesuai keadaan hari ini. */
data class TodayMessage(val title: String, val body: String, val tone: Tone)

private fun localTime(hhmm: String?): LocalTime? = hhmm?.let { runCatching { LocalTime.parse(it) }.getOrNull() }

private fun clockInTime(record: AttendanceRecord): LocalTime? =
    record.clockInAt?.let { runCatching { Instant.parse(it).atZone(ZoneId.of("Asia/Jakarta")).toLocalTime() }.getOrNull() }

/** Jam shift "17:00" ditulis seperti jam lain di aplikasi, "17.00". */
private fun shiftClock(hhmm: String): String = hhmm.replace(':', '.')

/**
 * Pesan sapaan kartu hari ini (D75), berubah sesuai keadaan: belum presensi, cuti, datang lebih awal,
 * tepat waktu, telat, lewat jam pulang, pulang otomatis, atau selesai. Murni agar bisa diuji tanpa layar.
 */
fun todayMessage(firstName: String, today: AttendanceRecord?, now: ZonedDateTime): TodayMessage {
    val name = firstName.ifBlank { "Pejuang" }
    val shiftStart = localTime(today?.shiftStart)
    val shiftEnd = localTime(today?.shiftEnd)
    return when {
        today?.clockInAt == null && today?.status == "leave" ->
            TodayMessage("Selamat beristirahat, $name", "Cuti atau izin Anda hari ini sudah tercatat.", Tone.Neutral)
        today?.clockInAt == null ->
            TodayMessage("Siap memulai hari, $name?", "Presensi masuk dengan verifikasi wajah dan lokasi.", Tone.Info)
        today.autoClockOut -> TodayMessage(
            "Pulang otomatis tercatat ${wibTime(today.clockOutAt)}",
            "Anda lupa presensi pulang. Bila masih bekerja, presensi pulang sekarang.",
            Tone.Warning,
        )
        today.clockOutAt != null -> TodayMessage(
            "Terima kasih atas kerja hari ini",
            "Masuk ${wibTime(today.clockInAt)}, pulang ${wibTime(today.clockOutAt)}. Sampai jumpa besok, $name.",
            Tone.Success,
        )
        // Shift malam (akhir lebih awal dari mulai) tidak memakai kalimat "waktunya pulang" agar tidak keliru.
        shiftEnd != null && (shiftStart == null || shiftStart < shiftEnd) && !now.toLocalTime().isBefore(shiftEnd) ->
            TodayMessage(
                "Waktunya pulang, $name",
                "Jam pulang ${shiftClock(today.shiftEnd!!)} sudah lewat. Presensi pulang bila sudah selesai bekerja.",
                Tone.Info,
            )
        today.lateMinutes > 0 -> TodayMessage(
            "Anda masuk telat ${durationText(today.lateMinutes)}",
            "Tetap semangat, $name. Jangan lupa presensi pulang ya.",
            Tone.Warning,
        )
        else -> {
            val early = shiftStart?.let { start -> clockInTime(today)?.let { Duration.between(it, start).toMinutes().toInt() } }
            TodayMessage(
                if (early != null && early >= 5) "Anda datang ${durationText(early)} lebih awal" else "Anda datang tepat waktu",
                "Terima kasih, $name. Jangan lupa presensi pulang ya.",
                Tone.Success,
            )
        }
    }
}

/** Seberapa jauh hari kerja berjalan, 0 sampai 1: menit kerja dibanding jam masuk sampai akhir shift (atau 8 jam). */
fun workProgress(today: AttendanceRecord?, now: ZonedDateTime): Float {
    if (today?.clockInAt == null) return 0f
    if (today.clockOutAt != null) return 1f
    val start = clockInTime(today)
    val end = localTime(today.shiftEnd)
    val planned = if (start != null && end != null) {
        Duration.between(start, end).toMinutes().toInt().let { if (it <= 0) it + 24 * 60 else it }
    } else {
        8 * 60
    }
    return (workedMinutesOf(today, now).toFloat() / planned.coerceAtLeast(1)).coerceIn(0f, 1f)
}

/** Jam shift kartu Beranda: dari presensi hari ini bila sudah masuk, selain itu dari jadwal shift hari ini. */
fun shiftHours(today: AttendanceRecord?, todayShift: TodayShift?): String? {
    val start = today?.shiftStart ?: todayShift?.start
    val end = today?.shiftEnd ?: todayShift?.end
    return if (start != null && end != null) "${shiftClock(start)} – ${shiftClock(end)}" else null
}

/**
 * Kartu jadwal shift Beranda (D75, desain A): judul tanggal, jam shift, kalimat sapaan sesuai keadaan, dan
 * tombol Masuk dan Pulang berdampingan. Tombol yang sedang berlaku berwarna hijau dan cukup diketuk.
 */
@Composable
private fun ShiftCard(
    me: Me,
    today: AttendanceRecord?,
    todayShift: TodayShift?,
    now: ZonedDateTime,
    onCapture: (String) -> Unit,
    area: AreaStatus? = null,
    onRequestLocation: () -> Unit = {},
) {
    val action = clockAction(me, today)
    val message = todayMessage(titleCaseName(me.fullName).substringBefore(" "), today, now)
    val hours = shiftHours(today, todayShift)
    val clockedIn = today?.clockInAt != null
    val activeShift = clockedIn && today?.clockOutAt == null
    Column(
        Modifier.fillMaxWidth().softShadow(CardShape, 14.dp).clip(CardShape).background(Hc.Surface).border(1.dp, Hc.Line, CardShape),
    ) {
        Row(
            Modifier.fillMaxWidth().background(Hc.BrandSoft).padding(horizontal = 16.dp, vertical = 10.dp),
            horizontalArrangement = Arrangement.Center,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (activeShift) {
                PulsingStatusDot()
                Box(Modifier.size(7.dp))
            }
            Text("Jadwal shift · ${longDateLabel(now.toLocalDate())}", style = figmaText(12, FontWeight.Bold, Hc.BrandDeep), maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        Column(Modifier.fillMaxWidth().padding(16.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(
                    when {
                        todayShift?.holiday == true && !clockedIn -> "Hari libur"
                        todayShift != null && !todayShift.workDay && !clockedIn -> "Di luar hari kerja shift"
                        else -> todayShift?.name ?: "Shift hari ini"
                    },
                    style = figmaText(13, FontWeight.Medium, Hc.InkSoft),
                )
                Text(hours ?: "Belum ada jadwal", style = figmaText(24, FontWeight.Bold, if (hours != null) Hc.Ink else Hc.InkMuted, tracking = -0.3f))
            }
            Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(message.title, style = figmaText(14, FontWeight.SemiBold, if (message.tone == Tone.Warning) Tone.Warning.content else Hc.Ink), textAlign = TextAlign.Center)
                Text(message.body, style = figmaText(12, color = Hc.InkSoft, lineHeight = 1.4f), textAlign = TextAlign.Center)
            }

            if (activeShift) {
                val progress by animateFloatAsState(workProgress(today, now), label = "progres kerja")
                Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
                    Box(Modifier.fillMaxWidth().height(6.dp).clip(RoundedCornerShape(50)).background(Hc.BrandSoft)) {
                        Box(Modifier.fillMaxWidth(progress).fillMaxHeight().clip(RoundedCornerShape(50)).background(Hc.Brand))
                    }
                    androidx.compose.animation.AnimatedContent(
                        targetState = durationLabel(workedMinutesOf(today!!, now)),
                        label = "durasi kerja hari ini",
                        modifier = Modifier.fillMaxWidth(),
                    ) { duration -> Text("$duration bekerja", style = figmaText(11, FontWeight.SemiBold, Hc.InkSoft), textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth()) }
                }
            }

            // Cek area hanya berguna sebelum presensi hari ini selesai.
            if (area != null && action.purpose != null && action.purpose != PURPOSE_FACE_ENROLL) AreaChip(area, onRequestLocation)
            ClockPair(action, today, onCapture)

            if (clockedIn) {
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(FigmaIcons.LocationTick, contentDescription = null, tint = Hc.BrandDeep, modifier = Modifier.size(15.dp))
                    Text(
                        listOfNotNull(today?.locationName, today?.let { workModeLabel(it.workMode) }).joinToString(" · "),
                        style = figmaText(12, FontWeight.Medium, Hc.InkSoft), maxLines = 1, overflow = TextOverflow.Ellipsis,
                    )
                }
            }
            if (action.note != null && today?.autoClockOut != true) {
                Text(action.note, style = figmaText(12, FontWeight.Medium, if (action.purpose != null) Hc.BrandDeep else Hc.InkSoft, lineHeight = 1.4f), textAlign = TextAlign.Center)
            }
        }
    }
}

/** Teks, nada, dan glyph chip area kantor (D76). */
fun areaLook(area: AreaStatus): Triple<String, Tone, String> = when (area) {
    AreaStatus.Checking -> Triple("Mengecek lokasi Anda…", Tone.Neutral, Fa.LocationDot)
    AreaStatus.NoPermission -> Triple("Izinkan lokasi untuk cek area kantor", Tone.Info, Fa.LocationDot)
    AreaStatus.Unavailable -> Triple("Lokasi belum terbaca. Nyalakan GPS.", Tone.Warning, Fa.LocationDot)
    AreaStatus.Anywhere -> Triple("WFA hari ini: bebas lokasi", Tone.Info, Fa.House)
    is AreaStatus.Inside -> Triple("Di area ${area.office}", Tone.Success, Fa.CircleCheck)
    is AreaStatus.Outside -> if (area.fieldAllowed) {
        Triple("Di luar area, tercatat dinas luar", Tone.Info, Fa.Briefcase)
    } else {
        Triple("Di luar area · ${distanceText(area.distanceM)} dari ${area.office}", Tone.Warning, Fa.LocationDot)
    }
}

private fun distanceText(m: Int): String = if (m >= 1000) "%.1f km".format(java.util.Locale("id"), m / 1000.0) else "$m m"

/**
 * Chip status area kantor di kartu shift: hijau di dalam area, kuning di luar, biru untuk WFA atau dinas luar.
 * Berganti dengan animasi dan bergetar ringan saat Pejuang masuk ke area (D76).
 */
@Composable
private fun AreaChip(area: AreaStatus, onRequestLocation: () -> Unit) {
    val view = LocalView.current
    var wasInside by remember { mutableStateOf<Boolean?>(null) }
    LaunchedEffect(area is AreaStatus.Inside) {
        val inside = area is AreaStatus.Inside
        if (inside && wasInside == false) view.performHapticFeedback(HapticFeedbackConstants.CONTEXT_CLICK)
        if (area is AreaStatus.Inside || area is AreaStatus.Outside) wasInside = inside
    }
    androidx.compose.animation.AnimatedContent(targetState = area, label = "status area") { shown ->
        val (text, tone, glyph) = areaLook(shown)
        Row(
            Modifier.clip(RoundedCornerShape(50)).background(tone.container)
                .then(if (shown == AreaStatus.NoPermission) Modifier.clickable(onClickLabel = "Izinkan lokasi", onClick = onRequestLocation) else Modifier)
                .padding(horizontal = 12.dp, vertical = 7.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(7.dp),
        ) {
            if (shown == AreaStatus.Checking) PulsingStatusDot() else FaGlyph(glyph, tone.content, 13.dp)
            Text(text, style = figmaText(12, FontWeight.SemiBold, tone.content), maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

/**
 * Tombol Masuk dan Pulang dalam satu bingkai, seperti "Clock in / Clock out" di aplikasi HRIS umumnya. Hanya
 * sisi yang berlaku yang bisa diketuk; sisi yang sudah tercatat menampilkan jamnya.
 */
@Composable
private fun ClockPair(action: ClockAction, today: AttendanceRecord?, onCapture: (String) -> Unit) {
    // Pendaftaran wajah dan status yang memblokir presensi memakai satu tombol penuh.
    if (action.purpose == PURPOSE_FACE_ENROLL) {
        AttendanceActionButton(action.label, enabled = true) { onCapture(PURPOSE_FACE_ENROLL) }
        return
    }
    val shape = RoundedCornerShape(18.dp)
    Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min).clip(shape).border(1.dp, Hc.Line, shape)) {
        ClockHalf(
            label = "Masuk",
            time = today?.clockInAt?.let { wibTime(it) },
            note = null,
            glyph = Fa.ClockIn,
            active = action.purpose == PURPOSE_CLOCK_IN,
            modifier = Modifier.weight(1f),
        ) { onCapture(PURPOSE_CLOCK_IN) }
        Box(Modifier.width(1.dp).fillMaxHeight().background(Hc.Line))
        ClockHalf(
            label = "Pulang",
            time = today?.clockOutAt?.let { wibTime(it) },
            note = "otomatis".takeIf { today?.autoClockOut == true },
            glyph = Fa.ClockOut,
            active = action.purpose == PURPOSE_CLOCK_OUT,
            modifier = Modifier.weight(1f),
        ) { onCapture(PURPOSE_CLOCK_OUT) }
    }
}

@Composable
private fun ClockHalf(label: String, time: String?, note: String?, glyph: String, active: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val view = LocalView.current
    val interaction = remember { MutableInteractionSource() }
    val pressed by interaction.collectIsPressedAsState()
    val scale by animateFloatAsState(if (pressed && active) 0.96f else 1f, label = "tekan")
    val content = when {
        active -> Color.White
        time != null -> Hc.Ink
        else -> Hc.InkMuted
    }
    Column(
        modifier
            .fillMaxHeight()
            .background(if (active) Hc.BrandDeep else Hc.Surface)
            .clickable(interactionSource = interaction, indication = ripple(), enabled = active, role = Role.Button, onClickLabel = "Presensi ${label.lowercase()}") {
                view.performHapticFeedback(if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) HapticFeedbackConstants.CONFIRM else HapticFeedbackConstants.VIRTUAL_KEY)
                onClick()
            }
            .graphicsLayer { scaleX = scale; scaleY = scale }
            .padding(vertical = 12.dp, horizontal = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(2.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(7.dp)) {
            FaGlyph(glyph, content, 17.dp)
            Text(label, style = figmaText(15, FontWeight.Bold, content))
        }
        Text(
            when {
                time != null && note != null -> "$time ($note)"
                time != null -> time
                active -> "Ketuk untuk presensi"
                else -> "--.--"
            },
            style = figmaText(11, FontWeight.Medium, if (active) Color.White.copy(alpha = 0.85f) else if (note != null) Tone.Warning.content else Hc.InkSoft),
        )
    }
}

@Composable
private fun PulsingStatusDot() {
    val pulse = rememberInfiniteTransition(label = "status presensi")
    val scale by pulse.animateFloat(0.84f, 1.2f, infiniteRepeatable(tween(900), RepeatMode.Reverse), label = "denyut")
    val alpha by pulse.animateFloat(0.62f, 1f, infiniteRepeatable(tween(900), RepeatMode.Reverse), label = "denyut alpha")
    Box(
        Modifier.size(8.dp).graphicsLayer { scaleX = scale; scaleY = scale; this.alpha = alpha }
            .clip(CircleShape).background(Hc.BrandBright),
    )
}

internal fun titleCaseName(value: String): String = value.trim().split(Regex("\\s+")).joinToString(" ") { word ->
    word.lowercase().replaceFirstChar { if (it.isLowerCase()) it.titlecase() else it.toString() }
}

/** Satu layanan di grid Beranda. */
private class Service(val glyph: String, val color: Color, val label: String, val count: Int, val onClick: () -> Unit)

/** Ubin layanan: ikon Font Awesome dalam kotak berbingkai, label pendek di bawahnya, dan angka merah bila ada yang menunggu. */
@Composable
private fun ServiceTile(service: Service, modifier: Modifier) {
    TactileWrapper(
        modifier
            .clip(RoundedCornerShape(16.dp))
            .semantics { contentDescription = if (service.count > 0) "${service.label}, ${service.count} baru" else service.label }
            .padding(vertical = 4.dp),
        onClick = service.onClick,
    ) {
        Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(7.dp)) {
            Box {
                FaBox(service.glyph, service.color, size = 54.dp)
                if (service.count > 0) CountPill(service.count, Modifier.align(Alignment.TopEnd).offset(x = 6.dp, y = (-6).dp))
            }
            Text(
                service.label,
                style = figmaText(11, FontWeight.Medium, Hc.Ink, lineHeight = 1.25f),
                textAlign = TextAlign.Center,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

/**
 * Banner carousel Beranda: latar warna tegas, judul, keterangan, tombol kecil, dan ikon Font Awesome di kotak berbingkai
 * di kanan, seperti banner pembaruan di aplikasi HRIS umumnya.
 */
@Composable
private fun UpdateBanner(glyph: String, color: Color, title: String, body: String, cta: String, onClick: () -> Unit) {
    Row(
        // Tinggi minimum, bukan tetap, agar tombol tidak tertimpa saat ukuran huruf diperbesar.
        Modifier.fillMaxWidth().heightIn(min = 132.dp).softShadow(CardShape, 10.dp).clip(CardShape).background(color)
            .clickable(onClickLabel = cta, onClick = onClick).padding(16.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(title, style = figmaText(15, FontWeight.Bold, Color.White, lineHeight = 1.25f), maxLines = 2, overflow = TextOverflow.Ellipsis)
                Text(body, style = figmaText(12, color = Color.White.copy(alpha = 0.82f), lineHeight = 1.35f), maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
            Text(
                cta,
                style = figmaText(11, FontWeight.Bold, color),
                modifier = Modifier.clip(RoundedCornerShape(50)).background(Color.White).padding(horizontal = 12.dp, vertical = 5.dp),
            )
        }
        FaBox(glyph, Color.White, size = 64.dp, background = Color.White.copy(alpha = 0.16f), border = Color.White.copy(alpha = 0.38f))
    }
}

/** Oranye khusus kartu e-monev (D80); cukup gelap agar teks putih tetap terbaca. */
private val EmonevOrange = Color(0xFFC2410C)

/** Ikon dan warna banner untuk notifikasi pengajuan (D73). */
private fun notificationLook(n: AppNotification): Pair<String, Color> = when (n.type) {
    "approval_pending" -> Fa.Hourglass to Color(0xFFB45309)
    "approval_escalated" -> Fa.Forward to Color(0xFF175CD3)
    else -> if (n.title.contains("ditolak", ignoreCase = true)) Fa.CircleXmark to Color(0xFFB42318) else Fa.CircleCheck to Color(0xFF15803D)
}

/** Daftar pengumuman terbaru di Beranda dengan tautan "Lihat semua". */
@Composable
private fun AnnouncementSection(items: List<MyAnnouncement>, onOpen: (MyAnnouncement) -> Unit, onAll: () -> Unit) {
    FigmaCard(top = 18.dp, bottom = 10.dp, gap = 4.dp) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Text("Pengumuman", style = figmaText(16, FontWeight.Bold), modifier = Modifier.weight(1f))
            Text(
                "Lihat semua",
                style = figmaText(13, FontWeight.SemiBold, Hc.BrandDeep),
                modifier = Modifier.clip(RoundedCornerShape(8.dp)).clickable(onClick = onAll).padding(horizontal = 6.dp, vertical = 4.dp),
            )
        }
        if (items.isEmpty()) {
            Text("Belum ada pengumuman.", style = figmaText(13, color = Hc.InkSoft), modifier = Modifier.padding(vertical = 10.dp))
        }
        items.take(3).forEachIndexed { i, a ->
            if (i > 0) Box(Modifier.fillMaxWidth().height(1.dp).background(Hc.Line))
            Row(
                Modifier.fillMaxWidth().clickable(onClickLabel = "Baca pengumuman") { onOpen(a) }.padding(vertical = 12.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                if (a.readAt == null) Box(Modifier.size(8.dp).clip(CircleShape).background(Hc.Danger))
                Text(
                    a.title,
                    style = figmaText(14, if (a.readAt == null) FontWeight.SemiBold else FontWeight.Normal, Hc.Ink, lineHeight = 1.35f),
                    maxLines = 2, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f),
                )
                Text(announcementDate(a.startsAt), style = figmaText(12, color = Hc.InkMuted))
            }
        }
    }
}

private fun announcementDate(iso: String): String = runCatching {
    val date = Instant.parse(iso).atZone(ZoneId.of("Asia/Jakarta")).toLocalDate()
    "${date.dayOfMonth} ${shortMonth(date)}"
}.getOrDefault("")

@Composable
private fun BannerAction(text: String, enabled: Boolean, onClick: () -> Unit) {
    Surface(
        onClick = onClick,
        enabled = enabled,
        shape = ControlShape,
        color = if (enabled) Tone.Info.content else Hc.Line,
        modifier = Modifier.alpha(if (enabled) 1f else 0.7f),
    ) {
        Text(
            text,
            style = MaterialTheme.typography.labelLarge,
            color = if (enabled) Color.White else Hc.InkMuted,
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 10.dp),
        )
    }
}
