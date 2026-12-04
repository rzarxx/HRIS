package id.albahjah.hris

import id.albahjah.hris.data.Payslip
import id.albahjah.hris.data.PayslipAttendance
import id.albahjah.hris.data.PayslipItem
import id.albahjah.hris.data.PayslipSummary
import id.albahjah.hris.ui.PayslipDetailContent
import id.albahjah.hris.ui.PayslipListContent
import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Paint
import androidx.compose.ui.graphics.asImageBitmap
import id.albahjah.hris.data.AnnouncementAttachment
import id.albahjah.hris.ui.AttachmentImage

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import app.cash.paparazzi.DeviceConfig
import app.cash.paparazzi.Paparazzi
import id.albahjah.hris.data.ApprovalItem
import id.albahjah.hris.data.ApprovalRequester
import id.albahjah.hris.data.ApprovalStep
import id.albahjah.hris.data.ApprovalSummary
import id.albahjah.hris.data.AttendanceRecord
import id.albahjah.hris.data.ClockOutcome
import id.albahjah.hris.data.FontSize
import id.albahjah.hris.data.LeaveBalance
import id.albahjah.hris.data.LeaveRequest
import id.albahjah.hris.data.LeaveType
import id.albahjah.hris.data.LeaveTypeRef
import id.albahjah.hris.data.Me
import id.albahjah.hris.data.MyAnnouncement
import id.albahjah.hris.data.Ref
import id.albahjah.hris.data.TodayShift
import id.albahjah.hris.location.AreaStatus
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.remember
import id.albahjah.hris.ui.FeatureTour
import id.albahjah.hris.ui.LocalTourTargets
import id.albahjah.hris.ui.TourTargets
import id.albahjah.hris.ui.AnnouncementDetailContent
import id.albahjah.hris.ui.AnnouncementListContent
import id.albahjah.hris.ui.AnnouncementPopupContent
import id.albahjah.hris.ui.Decision
import id.albahjah.hris.ui.FontSizeContent
import id.albahjah.hris.ui.DecisionContent
import id.albahjah.hris.ui.LeaveDetailContent
import id.albahjah.hris.ui.LeaveForm
import id.albahjah.hris.ui.LeaveFormContent
import id.albahjah.hris.ui.RequestsData
import id.albahjah.hris.ui.RequestsUi
import id.albahjah.hris.ui.RequestsView
import id.albahjah.hris.ui.SheetPreview
import java.time.LocalDate
import id.albahjah.hris.face.FaceFit
import id.albahjah.hris.face.LivenessState
import id.albahjah.hris.face.cameraMessage
import id.albahjah.hris.ui.CameraOverlay
import id.albahjah.hris.ui.ConsentContent
import id.albahjah.hris.ui.FailedContent
import id.albahjah.hris.ui.ChangePasswordContent
import id.albahjah.hris.ui.FigmaIcons
import id.albahjah.hris.ui.FigmaPopup
import id.albahjah.hris.ui.MainTab
import id.albahjah.hris.ui.MainTabs
import id.albahjah.hris.ui.PasswordForm
import id.albahjah.hris.ui.ChildDraft
import id.albahjah.hris.ui.ChildrenContent
import id.albahjah.hris.ui.ContactForm
import id.albahjah.hris.ui.FamilyForm
import id.albahjah.hris.ui.PersonalDataContent
import id.albahjah.hris.ui.HomeContent
import id.albahjah.hris.ui.HrisTheme
import id.albahjah.hris.ui.FaceCheckDone
import id.albahjah.hris.ui.FaceCheckDoneContent
import id.albahjah.hris.ui.ForgotForm
import id.albahjah.hris.ui.ForgotPasswordContent
import id.albahjah.hris.ui.ForgotStage
import id.albahjah.hris.ui.LoginContent
import id.albahjah.hris.ui.LoginForm
import id.albahjah.hris.ui.UpdateRequiredContent
import id.albahjah.hris.data.AppVersion
import id.albahjah.hris.ui.PermissionContent
import id.albahjah.hris.ui.ProgressContent
import id.albahjah.hris.ui.ResultContent
import id.albahjah.hris.ui.Wib
import org.junit.Rule
import org.junit.Test
import java.time.ZonedDateTime

/** Merender tiap layar dengan data contoh. PNG-nya diunggah CI untuk ditinjau. */
class ScreenshotTest {
    @get:Rule
    val paparazzi = Paparazzi(
        deviceConfig = DeviceConfig.PIXEL_5,
        theme = "android:Theme.Material.Light.NoActionBar",
        maxPercentDifference = 0.1,
    )

    private val now = ZonedDateTime.of(2026, 11, 9, 7, 45, 0, 0, Wib)

    private val me = Me(
        employeeId = "e1",
        fullName = "Siti Nurhaliza Rahmawati",
        nip = "2024.07.0153",
        email = "siti.nurhaliza@pejuang.id",
        position = "Staf Keuangan",
        subdivision = Ref("s1", "Akuntansi"),
        division = Ref("d1", "Keuangan"),
        deviceStatus = "approved",
        faceEnrolled = true,
    )

    private val today = AttendanceRecord(
        id = "a0",
        workDate = "2026-11-09",
        status = "present",
        clockInAt = "2026-11-09T00:42:00Z",
        workMode = "onsite",
        locationName = "Kantor Pusat Cirebon",
        shiftStart = "08:00",
        shiftEnd = "17:00",
    )

    /** Jadwal shift hari ini seperti dikirim server di meta riwayat presensi (D75). */
    private val shift = TodayShift(name = "Shift Pagi", start = "08:00", end = "17:00")

    private val history = listOf(
        today,
        AttendanceRecord("a1", "2026-11-06", "late", "2026-11-06T01:17:00Z", "2026-11-06T10:05:00Z", 17, 528, "onsite", "Kantor Pusat Cirebon"),
        AttendanceRecord("a2", "2026-11-05", "present", "2026-11-05T00:51:00Z", "2026-11-05T10:02:00Z", 0, 551, "wfa", null),
        AttendanceRecord("a3", "2026-11-04", "review", "2026-11-04T00:58:00Z", "2026-11-04T09:59:00Z", 0, 541, "field", null),
        AttendanceRecord("a4", "2026-11-03", "absent", null, null, 0, null, "onsite", null),
        AttendanceRecord("a5", "2026-10-31", "leave", null, null, 0, null, "onsite", null),
    )

    private val types = listOf(
        LeaveType("t1", "annual", "Cuti Tahunan", true, "statutory", null, true, LeaveBalance(2026, 12, 4, 8, "2025-07-01")),
        LeaveType("t2", "sick", "Sakit", true, "none", null, true),
        LeaveType("t3", "permit", "Izin", false, "none", null, true),
        LeaveType("t4", "maternity", "Cuti Melahirkan", true, "custom", 90, true, LeaveBalance(2026, 90, 0, 90)),
    )

    private fun step(order: Int, role: String, name: String?, status: String, note: String? = null, at: String? = null) =
        ApprovalStep(order, role, name, status, note, at)

    private val leaves = listOf(
        LeaveRequest(
            "l1", "e1", LeaveTypeRef("t1", "annual", "Cuti Tahunan"), "2026-11-16", "2026-11-18", 3,
            "Menghadiri pernikahan saudara di Cirebon.", "pending", "2026-11-09T00:10:00Z", null,
            listOf(step(1, "kadiv", "Umar Said", "approved", "Silakan, tugas sudah diserahkan.", "2026-11-09T00:30:00Z"), step(2, "sdm", null, "pending")),
        ),
        LeaveRequest(
            "l2", "e1", LeaveTypeRef("t2", "sick", "Sakit"), "2026-10-27", "2026-10-28", 2,
            "Demam, surat dokter terlampir di SDM.", "approved", "2026-10-27T01:00:00Z", "2026-10-27T06:00:00Z",
            listOf(step(1, "kadiv", "Umar Said", "approved", null, "2026-10-27T02:00:00Z"), step(2, "sdm", "Siti Aminah", "approved", "Semoga lekas sembuh.", "2026-10-27T06:00:00Z")),
        ),
        LeaveRequest(
            "l3", "e1", LeaveTypeRef("t3", "permit", "Izin"), "2026-09-14", "2026-09-14", 1,
            "Mengurus dokumen kependudukan.", "rejected", "2026-09-10T03:00:00Z", "2026-09-11T04:00:00Z",
            listOf(
                step(1, "kadiv", "Umar Said", "rejected", "Bertepatan dengan acara Maulid, mohon ajukan tanggal lain.", "2026-09-11T04:00:00Z"),
                step(2, "sdm", null, "skipped", "Pengajuan tidak disetujui."),
            ),
        ),
        LeaveRequest(
            "l4", "e1", LeaveTypeRef("t1", "annual", "Cuti Tahunan"), "2026-08-28", "2026-09-02", 4,
            "Libur keluarga.", "cancelled", "2026-08-01T03:00:00Z", "2026-08-02T03:00:00Z",
            listOf(step(1, "kadiv", null, "skipped", "Pengajuan dibatalkan."), step(2, "sdm", null, "skipped", "Pengajuan dibatalkan.")),
        ),
    )

    private val pending = listOf(
        ApprovalItem(
            "p1", "leave", "x1", 1, "kadiv", "pending", ApprovalRequester("e7", "Ahmad Fauzi", "Pengajaran"),
            ApprovalSummary("Cuti Tahunan", "2026-11-23", "2026-11-25", 3, "Umrah bersama orang tua, sudah koordinasi dengan wali kelas pengganti."),
            createdAt = "2026-11-08T02:00:00Z",
        ),
        ApprovalItem(
            "p2", "leave", "x2", 1, "kadiv", "pending", ApprovalRequester("e8", "Nur Aisyah", "Keuangan"),
            ApprovalSummary("Sakit", "2026-11-09", "2026-11-09", 1, "Demam sejak semalam."),
            createdAt = "2026-11-09T00:20:00Z",
        ),
    )

    private val requestsData = RequestsData(types = types, leaves = leaves)

    private val announcements = listOf(
        MyAnnouncement(
            "n1", "Selamat datang di HRIS Pejuang",
            "Mulai bulan ini presensi, pengajuan cuti, dan slip ubar dapat diakses lewat aplikasi HRIS Pejuang. " +
                "Bila ada kendala, hubungi tim SDM di ruang administrasi.",
            "popup", "2026-11-04T01:00:00Z", "2026-12-04T01:00:00Z", 10, readWaitSeconds = 10,
        ),
        MyAnnouncement(
            "n2", "Briefing keselamatan kerja",
            "Seluruh Pejuang divisi Operasional wajib mengikuti briefing K3 setiap Senin pukul 07.45 WIB di halaman gudang.",
            "banner", "2026-10-28T01:00:00Z", null, 10, readWaitSeconds = 10,
        ),
        MyAnnouncement(
            "n3", "Upacara Hari Pahlawan", "Tanggal 10 November tetap masuk kerja seperti biasa. Upacara singkat pukul 08.00 WIB.",
            "banner", "2026-11-06T01:00:00Z", "2026-11-11T01:00:00Z", 10,
            openedAt = "2026-11-06T02:00:00Z", readAt = "2026-11-06T02:00:15Z",
        ),
    )

    private val footer = "© 2026 PUTI (Pusat Teknologi Informasi) Al Bahjah"

    private fun shot(fontScale: Float = 1f, content: @Composable () -> Unit) = paparazzi.snapshot { HrisTheme(fontScale) { content() } }

    @Test
    fun login() = shot {
        LoginContent(
            form = LoginForm(identifier = "2024.07.0153", password = "rahasia"),
            showServer = false,
            version = "0.4.0",
            crash = null,
            onCopyCrash = {}, onDismissCrash = {}, onServer = {}, onIdentifier = {}, onPassword = {}, onMfa = {}, onSubmit = {}, footer = footer,
        )
    }

    @Test
    fun loginDebugWithError() = shot {
        LoginContent(
            form = LoginForm(
                server = "http://192.168.1.10:8080",
                identifier = "siti@pejuang.id",
                password = "salah",
                askMfa = true,
                error = "NIPY, email, nomor WA, atau kata sandi belum sesuai. Silakan periksa kembali.",
            ),
            showServer = true,
            version = "0.4.0",
            crash = "2026-11-09 07:40:00 WIB · v0.2.0\njava.lang.IllegalStateException: contoh",
            onCopyCrash = {}, onDismissCrash = {}, onServer = {}, onIdentifier = {}, onPassword = {}, onMfa = {}, onSubmit = {}, footer = footer,
        )
    }

    @Test
    fun loginRemembered() = shot {
        LoginContent(
            form = LoginForm(identifier = "2024.07.0153", password = "rahasia1234", remember = true, passwordSaved = true, savedAccount = true),
            showServer = false,
            version = "0.14.0",
            crash = null,
            onCopyCrash = {}, onDismissCrash = {}, onServer = {}, onIdentifier = {}, onPassword = {}, onMfa = {}, onSubmit = {}, footer = footer,
        )
    }

    @Test
    fun updateRequired() = shot {
        UpdateRequiredContent(AppVersion(latestCode = 14000, latestName = "0.14.0", minCode = 14000, notes = "Aplikasi tetap bisa dibuka saat offline."), onUpdate = {})
    }

    @Test
    fun forgotPassword() = shot {
        forgot(ForgotForm(identifier = "2024.07.0153"))
    }

    /** Kode OTP dari email (D78). */
    @Test
    fun forgotPasswordSent() = shot {
        forgot(
            ForgotForm(
                stage = ForgotStage.Code,
                identifier = "2024.07.0153",
                code = "482",
                notice = "Bila akun terdaftar dan memiliki email, kode dan tautan atur ulang kata sandi sudah dikirim.",
            ),
        )
    }

    /** Tanpa email: kata sandi baru lalu verifikasi wajah dari HP ini (D78). */
    @Test
    fun forgotPasswordFace() = shot {
        forgot(ForgotForm(stage = ForgotStage.FacePassword, identifier = "2024.07.0153", error = "Ulangi kata sandi belum sama."))
    }

    @androidx.compose.runtime.Composable
    private fun forgot(form: ForgotForm) {
        ForgotPasswordContent(
            form = form, onIdentifier = {}, onCode = {}, onPassword = {}, onConfirm = {}, onBack = {},
            onSendCode = {}, onUseFace = {}, onSubmitCode = {}, onStartFace = {},
        )
    }

    /** Masa tenggang kata sandi awal (D77): pengingat dengan batas waktu, fitur tetap terbuka. */
    @Test
    fun homePasswordGrace() = shot {
        HomeContent(
            me = me.copy(mustChangePassword = true, passwordChangeDueAt = "2026-11-11T00:42:00Z"), today = null, now = now.withHour(7),
            refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
        )
    }

    @Test
    fun homeClockedIn() = shot {
        HomeContent(
            me = me, today = today, now = now, refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
            area = AreaStatus.Inside("Kantor Pusat Cirebon"),
        )
    }

    @Test
    fun homeOutsideArea() = shot {
        HomeContent(
            me = me, today = null, now = now.withHour(7), refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
            area = AreaStatus.Outside("Kantor Pusat Cirebon", 240, fieldAllowed = false),
        )
    }

    @Test
    fun homeNewDevice() = shot {
        HomeContent(
            me = me.copy(deviceStatus = "pending", faceEnrolled = false), today = null, now = now.withHour(19),
            refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
        )
    }

    /** HP baru dengan wajah terdaftar: bisa disetujui sendiri lewat wajah (D78). */
    @Test
    fun homeNewDeviceFace() = shot {
        HomeContent(
            me = me.copy(deviceStatus = "pending"), today = null, now = now.withHour(7),
            refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
        )
    }

    /** Hasil verifikasi wajah mandiri (D78). */
    @Test
    fun faceCheckDone() = shot {
        FaceCheckDoneContent(FaceCheckDone("HP disetujui", "HP ini sekarang terdaftar dan siap dipakai presensi. HP lama otomatis dilepas.", "Kembali ke beranda"), onDone = {})
    }

    @Test
    fun homeUpdateAvailable() = shot {
        HomeContent(
            me = me, today = today, now = now, refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
            update = AppVersion(latestCode = 14000, latestName = "0.14.0", notes = "Kunci aplikasi dengan sidik jari."),
        )
    }

    @Test
    fun homeOffline() = shot {
        HomeContent(
            me = me, today = today.copy(status = "late", lateMinutes = 75), now = now, refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
            offlineSince = now.minusMinutes(20).toInstant().toEpochMilli(),
        )
    }

    @Test
    fun consent() = shot { ConsentContent(onAccept = {}, onCancel = {}) }

    @Test
    fun permissionDenied() = shot { PermissionContent(denied = true, onRequest = {}, onOpenSettings = {}, onCancel = {}) }

    @Test
    fun sending() = shot {
        ProgressContent(
            "Presensi masuk", "Memverifikasi wajah", "Memeriksa keamanan HP dan mencocokkan wajah. Sebentar lagi selesai.", null,
            stages = listOf("Foto wajah", "Lokasi", "Verifikasi"), stage = 2,
        )
    }

    private fun cameraShot(state: LivenessState, lowLight: Boolean = false) = shot {
        val message = cameraMessage(state, shots = 1, taken = 0)
        Box(
            Modifier
                .fillMaxSize()
                .background(Brush.verticalGradient(listOf(Color(0xFF6B7280), Color(0xFF374151)))),
        ) {
            CameraOverlay(
                title = "Presensi masuk",
                message = message.text,
                phase = message.phase,
                gesture = "Kedipkan mata",
                onClose = {},
                progress = message.progress,
                lowLight = lowLight,
            )
        }
    }

    @Test
    fun cameraLowLight() = cameraShot(LivenessState.Waiting("Tahan posisi", aligned = true, progress = 0.4f), lowLight = true)

    @Test
    fun camera() = cameraShot(LivenessState.Waiting("Kedipkan mata"))

    /** Belum ada wajah: oval putih netral. */
    @Test
    fun cameraNeutral() = cameraShot(LivenessState.NoFace)

    /** Wajah pas di oval: oval hijau dan cincin kemajuan menahan posisi. */
    @Test
    fun cameraAligned() = cameraShot(LivenessState.Waiting(FaceFit.Fit.hint, aligned = true, progress = 0.5f))

    @Test
    fun cameraTooFar() = cameraShot(LivenessState.Waiting(FaceFit.TooSmall.hint))

    @Test
    fun resultSuccess() = shot {
        ResultContent(ClockOutcome("Presensi masuk tercatat", "Lokasi: Kantor Pusat Cirebon.", false), now, onClose = {})
    }

    @Test
    fun resultReview() = shot {
        ResultContent(ClockOutcome("Presensi pulang tercatat", "Jam kerja 8 jam 47 menit.", true), now.withHour(17), onClose = {})
    }

    @Test
    fun failed() = shot {
        FailedContent("Presensi masuk", "Wajah tidak cocok dengan data terdaftar. Coba lagi di tempat yang lebih terang.", onRetry = {}, onClose = {})
    }

    private fun tabs(
        tab: MainTab,
        me: Me = this.me,
        rows: List<AttendanceRecord>? = history,
        error: String? = null,
        popup: Boolean = false,
        requests: RequestsUi = RequestsUi(data = requestsData),
    ) = shot {
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = tab, onTab = {}, me = me, records = rows, historyError = error, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                requests = requests,
            )
            if (popup) {
                FigmaPopup(
                    icon = FigmaIcons.Logout, title = "Keluar dari aplikasi?",
                    body = "Anda perlu masuk lagi dengan NIPY, email, atau nomor WA dan kata sandi untuk presensi berikutnya.",
                    primary = "Ya, keluar", onPrimary = {}, secondary = "Batal", danger = true,
                )
            }
        }
    }

    @Test
    fun tabHome() = tabs(MainTab.Home)

    /** Panduan fitur setelah login (D76): sambutan dan sorotan kartu shift. */
    @Test
    fun homeTourWelcome() = tourShot(0)

    @Test
    fun homeTourShift() = tourShot(1)

    @Test
    fun homeTourBell() = tourShot(2)

    @Test
    fun homeTourServices() = tourShot(3)

    /** Langkah menu bawah memakai MainTabs karena bar menu ada di sana. */
    @Test
    fun homeTourNav() = shot {
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = MainTab.Home, onTab = {}, me = me, records = history, historyError = null, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                requests = RequestsUi(data = requestsData),
                showTour = true, tourStartStep = 4,
            )
        }
    }

    private fun tourShot(step: Int) = shot {
        val targets = remember { TourTargets() }
        CompositionLocalProvider(LocalTourTargets provides targets) {
            Box(Modifier.fillMaxSize()) {
                HomeContent(
                    me = me, today = null, now = now.withHour(7), refreshing = false, crash = null, todayShift = shift,
                    onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
                    area = AreaStatus.Inside("Kantor Pusat Cirebon"),
                )
                FeatureTour(targets, onDone = {}, startStep = step)
            }
        }
    }

    @Test
    fun tabAttendanceClockedIn() = tabs(MainTab.Attendance)

    @Test
    fun tabAttendanceNewDevice() = tabs(MainTab.Attendance, me.copy(deviceStatus = "pending", faceEnrolled = false), rows = emptyList())

    @Test
    fun tabAttendanceError() = tabs(MainTab.Attendance, rows = null, error = "Tidak bisa terhubung ke server. Periksa koneksi internet.")

    @Test
    fun tabRequests() = tabs(MainTab.Requests)

    @Test
    fun tabRequestsLoading() = tabs(MainTab.Requests, requests = RequestsUi(data = RequestsData(refreshing = true)))

    @Test
    fun tabRequestsEmptyNewEmployee() = tabs(
        MainTab.Requests,
        requests = RequestsUi(
            data = RequestsData(
                types = listOf(types[0].copy(balance = LeaveBalance(2026, 0, 0, 0, "2027-07-01")), types[1], types[2]),
                leaves = emptyList(),
            ),
        ),
    )

    @Test
    fun tabRequestsError() = tabs(
        MainTab.Requests,
        requests = RequestsUi(data = RequestsData(error = "Tidak bisa terhubung ke server. Periksa koneksi internet.")),
    )

    @Test
    fun tabRequestsApproverMine() = tabs(
        MainTab.Requests,
        requests = RequestsUi(data = requestsData.copy(pending = pending), canApprove = true),
    )

    @Test
    fun tabRequestsInbox() = tabs(
        MainTab.Requests,
        requests = RequestsUi(data = requestsData.copy(pending = pending), canApprove = true, view = RequestsView.Inbox),
    )

    @Test
    fun tabRequestsInboxEmpty() = tabs(
        MainTab.Requests,
        requests = RequestsUi(data = requestsData.copy(pending = emptyList()), canApprove = true, view = RequestsView.Inbox),
    )

    @Test
    fun fontSizeScreen() = shot { FontSizeContent(FontSize.Large, onPick = {}, onBack = {}) }

    @Test
    fun homeExtraLargeFont() = shot(FontSize.ExtraLarge.scale) {
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = MainTab.Home, onTab = {}, me = me, records = history, historyError = null, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                announcements = announcements, footer = footer,
            )
        }
    }

    @Test
    fun profileSmallFont() = shot(FontSize.Small.scale) {
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = MainTab.Profile, onTab = {}, me = me, records = history, historyError = null, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                footer = footer, fontSize = FontSize.Small,
            )
        }
    }

    @Test
    fun homeWithAnnouncements() = shot {
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = MainTab.Home, onTab = {}, me = me, records = history, historyError = null, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                announcements = announcements,
            )
        }
    }

    @Test
    fun homeNotificationStack() = shot {
        // Lebih dari satu pemberitahuan: kartu bertumpuk yang bisa digeser dengan titik penanda (D73).
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = MainTab.Home, onTab = {}, me = me, records = history, historyError = null, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                announcements = announcements,
                notifications = listOf(
                    id.albahjah.hris.data.AppNotification(
                        id = "n1", type = "approval_pending", refId = "a1", title = "Pengajuan cuti/izin menunggu persetujuan",
                        body = "Siti Aminah mengajukan cuti/izin. Buka Persetujuan untuk memutuskan.", createdAt = "2026-11-30T02:00:00Z",
                    ),
                    id.albahjah.hris.data.AppNotification(
                        id = "n2", type = "request_decided", refId = "r1", title = "Pengajuan cuti/izin disetujui",
                        body = "Pengajuan Anda sudah disetujui.", createdAt = "2026-11-30T01:00:00Z",
                    ),
                ),
            )
        }
    }

    @Test
    fun announcementPopupCountdown() = shot {
        Box(Modifier.fillMaxSize()) {
            MainTabs(
                tab = MainTab.Home, onTab = {}, me = me, records = history, historyError = null, now = now, refreshing = false, crash = null, todayShift = shift,
                onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onRefresh = {}, onPersonalData = {}, onChangePassword = {}, onLogout = {},
                announcements = announcements,
            )
            AnnouncementPopupContent(announcements[0], wait = 7, busy = false, error = null, onRead = {}, onLater = {})
        }
    }

    @Test
    fun announcementPopupReady() = shot {
        Box(Modifier.fillMaxSize()) {
            AnnouncementPopupContent(announcements[0], wait = 0, busy = false, error = null, onRead = {}, onLater = {})
        }
    }

    private fun announcementPoster() = Bitmap.createBitmap(600, 400, Bitmap.Config.ARGB_8888).apply {
        eraseColor(android.graphics.Color.rgb(220, 245, 235))
        val canvas = Canvas(this)
        val paint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = android.graphics.Color.rgb(20, 80, 60); textSize = 40f }
        canvas.drawText("KAJIAN PEJUANG", 40f, 100f, paint)
        paint.textSize = 28f
        canvas.drawText("Ahad, pukul 08.00 WIB", 40f, 170f, paint)
        canvas.drawText("Aula utama", 40f, 220f, paint)
    }.asImageBitmap()

    @Test
    fun announcementPopupInlineImage() {
        val poster = announcementPoster()
        val attachment = AnnouncementAttachment("poster", "Jadwal.png", "image/png", 12000)
        shot {
            Box(Modifier.fillMaxSize()) {
                AnnouncementPopupContent(announcements[0].copy(attachments = listOf(attachment)), wait = 0, busy = false, error = null, onRead = {}, onLater = {},
                    attachmentContent = { AttachmentImage(poster, it.fileName, inline = true) })
            }
        }
    }

    @Test
    fun announcementDetailInlineImage() {
        val poster = announcementPoster()
        val attachment = AnnouncementAttachment("poster", "Jadwal.png", "image/png", 12000)
        shot {
            AnnouncementDetailContent(announcements[1].copy(attachments = listOf(attachment)), wait = 0, busy = false, error = null, onBack = {}, onRead = {},
                attachmentContent = { AttachmentImage(poster, it.fileName, inline = true) })
        }
    }

    @Test
    fun announcementList() = shot { AnnouncementListContent(announcements, onBack = {}, onOpen = {}) }

    @Test
    fun announcementListEmpty() = shot { AnnouncementListContent(emptyList(), onBack = {}, onOpen = {}) }

    @Test
    fun announcementDetailWaiting() = shot {
        AnnouncementDetailContent(announcements[1], wait = 4, busy = false, error = null, onBack = {}, onRead = {})
    }

    @Test
    fun announcementDetailRead() = shot {
        AnnouncementDetailContent(announcements[2], wait = 0, busy = false, error = null, onBack = {}, onRead = {})
    }

    @Test
    fun tabHomeApprover() = tabs(MainTab.Home, requests = RequestsUi(data = requestsData.copy(pending = pending), canApprove = true))

    @Test
    fun leaveDetailPending() = shot { LeaveDetailContent(leaves[0], "Anda", cancelling = false, onBack = {}, onCancel = {}) }

    @Test
    fun leaveDetailRejected() = shot { LeaveDetailContent(leaves[2], "Anda", cancelling = false, onBack = {}, onCancel = {}) }

    @Test
    fun leaveFormFilled() = shot {
        SheetPreview {
            LeaveFormContent(
                form = LeaveForm(typeId = "t1", start = LocalDate.of(2026, 11, 16), end = LocalDate.of(2026, 11, 18), reason = "Menghadiri pernikahan saudara di Cirebon."),
                types = types, onType = {}, onPickDates = {}, onReason = {}, onSubmit = {}, onCancel = {},
            )
        }
    }

    @Test
    fun leaveFormErrors() = shot {
        SheetPreview {
            LeaveFormContent(
                form = LeaveForm(
                    typeId = "t1", start = LocalDate.of(2026, 11, 16), end = LocalDate.of(2026, 11, 27),
                    errors = mapOf("leave_type_id" to "Sisa Cuti Tahunan tahun 2026 tinggal 8 hari, pengajuan ini 10 hari kerja.", "reason" to "Alasan wajib diisi, minimal 3 karakter."),
                ),
                types = types, onType = {}, onPickDates = {}, onReason = {}, onSubmit = {}, onCancel = {},
            )
        }
    }

    @Test
    fun decisionReject() = shot {
        SheetPreview {
            DecisionContent(
                decision = Decision(pending[0], approve = false), note = "", busy = false,
                error = "Tulis alasan penolakan, minimal 3 karakter. Alasan ini dibaca pemohon.",
                steps = listOf(step(1, "kadiv", "Hasan Basri", "pending"), step(2, "sdm", null, "waiting")),
                onNote = {}, onSubmit = {}, onSwitch = {}, onCancel = {},
            )
        }
    }

    @Test
    fun decisionApprove() = shot {
        SheetPreview {
            DecisionContent(
                decision = Decision(pending[1], approve = true), note = "Semoga lekas sembuh.", busy = false, error = null,
                steps = null, onNote = {}, onSubmit = {}, onSwitch = {}, onCancel = {},
            )
        }
    }

    @Test
    fun tabProfile() = tabs(MainTab.Profile)

    @Test
    fun logoutPopup() = tabs(MainTab.Profile, popup = true)

    @Test
    fun personalData() = shot { PersonalDataContent(me, onBack = {}) }

    @Test
    fun personalDataPendingEmail() = shot { PersonalDataContent(me.copy(pendingEmail = "siti.baru@gmail.com"), onBack = {}) }

    @Test
    fun personalDataEmailChange() = shot {
        PersonalDataContent(
            me.copy(phone = "6281234567001"),
            onBack = {},
            form = ContactForm(phone = "081234567001", email = "siti@albahjah.or.id", errors = mapOf("current_password" to "Kata sandi saat ini belum sesuai. Silakan periksa kembali.")),
        )
    }

    @Test
    fun children() = shot {
        ChildrenContent(
            FamilyForm(
                hasChildren = true,
                count = "2",
                children = listOf(ChildDraft(name = "Aisyah Rahmawati", gender = "P", birthPlace = "Cirebon", birthDate = "2015-04-02", relation = "kandung", education = "sd_mi", school = "MI Al Bahjah")),
            ),
            onBack = {},
        )
    }

    @Test
    fun changePasswordError() = shot {
        ChangePasswordContent(
            form = PasswordForm(current = "lama-sekali", next = "pendek", repeat = "beda", error = "Kata sandi saat ini belum sesuai. Silakan periksa kembali."),
            onCurrent = {}, onNext = {}, onRepeat = {}, onSubmit = {}, onBack = {}, onFinished = {},
        )
    }

    @Test
    fun changePasswordDone() = shot {
        ChangePasswordContent(form = PasswordForm(done = true), onCurrent = {}, onNext = {}, onRepeat = {}, onSubmit = {}, onBack = {}, onFinished = {})
    }

    private val slips = listOf(
        PayslipSummary("p2", 2026, 11, "2026-10-26", "2026-11-25", "final", "5109577.00", unread = true),
        PayslipSummary("p1", 2026, 10, "2026-09-26", "2026-10-25", "paid", "4980000.00"),
    )

    @Test
    fun payslipList() = shot { PayslipListContent(slips, error = null, onOpen = {}, onRetry = {}) }

    @Test
    fun payslipListEmpty() = shot { PayslipListContent(emptyList(), error = null, onOpen = {}, onRetry = {}) }

    private val emonevPeriod = id.albahjah.hris.data.EmonevPeriod(
        id = "p1", title = "E-monev Semester 1 2027", description = "Nilai rekan sesuai keseharian di tempat kerja.",
        startsOn = "2027-01-05", endsOn = "2027-01-12", status = "open",
        criteria = listOf(
            id.albahjah.hris.data.EmonevCriterion("c1", "Disiplin", "Tepat waktu dan mematuhi aturan kerja."),
            id.albahjah.hris.data.EmonevCriterion("c2", "Kerja sama", "Membantu rekan dan mudah diajak bekerja sama."),
        ),
    )

    @Test
    fun homeEmonevPending() = shot {
        HomeContent(
            me = me, today = today, now = now, refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
            update = AppVersion(latestCode = 14000, latestName = "0.14.0", notes = "Kunci aplikasi dengan sidik jari."),
            emonevPending = true,
        )
    }

    @Test
    fun emonevLockedTab() = shot {
        id.albahjah.hris.ui.EmonevLockedContent("Pengajuan", "Cuti, izin, dan pengajuan lain", onEmonev = {})
    }

    @Test
    fun emonevForm() = shot {
        id.albahjah.hris.ui.EmonevForm(
            id.albahjah.hris.data.EmonevCurrent(
                emonevPeriod,
                listOf(
                    id.albahjah.hris.data.EmonevRatee("a", "AHMAD FAUZI", position = "Staf Gudang", subdivisionName = "Gudang"),
                    id.albahjah.hris.data.EmonevRatee("b", "Budi Santoso", subdivisionName = "Gudang"),
                ),
            ),
            id.albahjah.hris.data.EmonevDraft("p1", scores = mapOf("a" to mapOf("c1" to 5, "c2" to 4)), comments = mapOf("a" to "Selalu siap membantu.")),
            onChange = {},
        )
    }

    @Test
    fun emonevResults() = shot {
        id.albahjah.hris.ui.EmonevResultsContent(
            listOf(
                id.albahjah.hris.data.EmonevMyResult(
                    emonevPeriod.copy(status = "closed"), raterCount = 6, overall = 4.25,
                    scores = listOf(
                        id.albahjah.hris.data.EmonevScore("c1", "Disiplin", 4.5),
                        id.albahjah.hris.data.EmonevScore("c2", "Kerja sama", 4.0),
                    ),
                    comments = listOf("Rajin dan tepat waktu.", "Perlu lebih sering berbagi informasi."),
                ),
                id.albahjah.hris.data.EmonevMyResult(emonevPeriod.copy(id = "p0", title = "E-monev Uji Coba", status = "closed"), raterCount = 2, hidden = true),
            ),
            error = null, onRetry = {}, onBack = {},
        )
    }

    @Test
    fun payslipDetail() = shot {
        PayslipDetailContent(
            slip = Payslip(
                id = "p2", documentNumber = "SU/2026/11/8F0C2A1E", year = 2026, month = 11,
                startDate = "2026-10-26", endDate = "2026-11-25", status = "final", nip = "PJ20190004",
                fullName = "Agus Permana", position = "Petugas Gudang", division = "Operasional", subdivision = "Gudang",
                attendance = PayslipAttendance(workDays = "23", presentDays = 22, lateCount = 2, lateMinutes = 35, absentDays = 1),
                items = listOf(
                    PayslipItem("UBAR_POKOK", "Ubar pokok", "earning", amount = "4600000.00"),
                    PayslipItem("LEMBUR", "Lembur", "earning", quantity = "4.00", rate = "20000.00", amount = "80000.00"),
                    PayslipItem("TUNJ_JABATAN", "Tunjangan jabatan", "earning", amount = "750000.00"),
                    PayslipItem("POT_ALPHA", "Potongan alpha", "deduction", amount = "176923.00"),
                    PayslipItem("PPH21", "PPh 21", "deduction", amount = "143500.00"),
                ),
                gross = "5430000.00", deductions = "320423.00", net = "5109577.00",
            ),
            onBack = {}, onViewPdf = {}, onDownload = {}, onShare = {},
        )
    }

    @Test
    fun homePayslipReady() = shot {
        HomeContent(
            me = me, today = today, now = now, refreshing = false, crash = null, todayShift = shift,
            onCopyCrash = {}, onDismissCrash = {}, onCapture = {}, onHistory = {}, onRefresh = {}, onLogout = {},
            newPayslip = slips[0], unreadPayslips = 1,
        )
    }
}
