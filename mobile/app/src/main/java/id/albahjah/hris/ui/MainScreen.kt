package id.albahjah.hris.ui

import android.Manifest
import android.content.pm.PackageManager
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.ui.platform.LocalContext
import androidx.core.content.ContextCompat
import id.albahjah.hris.data.TodayPlace
import id.albahjah.hris.location.AreaStatus
import id.albahjah.hris.location.Fix
import id.albahjah.hris.location.LocationReader
import id.albahjah.hris.location.areaStatus
import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.ExperimentalSharedTransitionApi
import androidx.compose.animation.SharedTransitionLayout
import androidx.compose.foundation.background
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Snackbar
import androidx.compose.material3.Text
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Color
import dev.chrisbanes.haze.HazeState
import dev.chrisbanes.haze.hazeSource
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import androidx.compose.ui.draw.shadow
import androidx.compose.foundation.shape.RoundedCornerShape
import id.albahjah.hris.BuildConfig
import androidx.lifecycle.compose.LifecycleResumeEffect
import id.albahjah.hris.data.AnnouncementAttachment
import id.albahjah.hris.data.AppNotification
import id.albahjah.hris.data.AppVersion
import id.albahjah.hris.data.UpdateLevel
import id.albahjah.hris.data.AttendanceRecord
import id.albahjah.hris.data.TodayShift
import id.albahjah.hris.data.FontSize
import id.albahjah.hris.data.Me
import id.albahjah.hris.data.MyAnnouncement
import id.albahjah.hris.data.Payslip
import id.albahjah.hris.data.PayslipSummary
import id.albahjah.hris.data.Repository
import id.albahjah.hris.data.toApiError
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.time.ZonedDateTime

/** Halaman di atas tab yang dibuka dari Profil. */
private enum class SubPage { PersonalData, Children, Password, FontSize, EmonevResults }

/**
 * Kerangka aplikasi setelah masuk: memuat profil dan presensi sekali, lalu menampilkan lima tab
 * dengan navigasi bawah Figma.
 */
@Composable
@OptIn(ExperimentalSharedTransitionApi::class)
fun MainScreen(
    repository: Repository,
    crash: String?,
    onDismissCrash: () -> Unit,
    onCapture: (String) -> Unit,
    onLoggedOut: () -> Unit,
    /** Memulai pembaruan: Play in-app update bila terpasang dari Play Store, selain itu membuka tautan (D63). */
    onStartUpdate: (String) -> Unit = {},
    /** Pembaca lokasi untuk cek area kantor langsung di Beranda (D76); null di pratinjau. */
    location: LocationReader? = null,
) {
    val scope = rememberCoroutineScope()
    val clipboard = LocalClipboardManager.current
    var tab by rememberSaveable { mutableStateOf(MainTab.Home) }
    var sub by rememberSaveable { mutableStateOf<SubPage?>(null) }
    var askLogout by rememberSaveable { mutableStateOf(false) }
    var me by remember { mutableStateOf<Me?>(null) }
    var records by remember { mutableStateOf<List<AttendanceRecord>?>(null) }
    var historyError by remember { mutableStateOf<String?>(null) }
    var todayShift by remember { mutableStateOf<TodayShift?>(null) }
    var todayPlace by remember { mutableStateOf<TodayPlace?>(null) }
    // Posisi terakhir untuk cek area kantor; null saat belum terbaca.
    var areaFix by remember { mutableStateOf<Fix?>(null) }
    var areaReadFailed by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var loading by remember { mutableStateOf(true) }
    var reload by remember { mutableIntStateOf(0) }
    var captureNeedsRefresh by remember { mutableStateOf(false) }
    val requests = remember(repository) { RequestsController(repository, scope) }
    var requestsView by rememberSaveable { mutableStateOf(RequestsView.Mine) }
    var openLeaveId by rememberSaveable { mutableStateOf<String?>(null) }
    var leaveForm by rememberSaveable { mutableStateOf(false) }
    var deciding by remember { mutableStateOf<Decision?>(null) }
    val announcements = remember(repository) { AnnouncementsController(repository, scope) }
    var openAnnouncementId by rememberSaveable { mutableStateOf<String?>(null) }
    var announcementList by rememberSaveable { mutableStateOf(false) }
    // Lampiran yang sedang dibuka: (id pengumuman, lampiran).
    var viewing by remember { mutableStateOf<Pair<String, AnnouncementAttachment>?>(null) }
    val payslips = remember(repository) { PayslipController(repository, scope) }
    // Notifikasi pengajuan dan slip (D73), dimuat bersama pengumuman setiap aplikasi kembali ke depan.
    val notices = remember(repository) { NotificationController(repository, scope) }
    var openPayslipId by rememberSaveable { mutableStateOf<String?>(null) }
    // PDF slip yang sedang dibuka layar penuh.
    var viewingSlip by remember { mutableStateOf<Payslip?>(null) }
    // Pop-up yang ditunda ("Nanti saja") tidak muncul lagi sampai aplikasi dibuka lagi dari latar belakang.
    var postponed by remember { mutableStateOf(setOf<String>()) }
    val snackbar = remember { SnackbarHostState() }
    val notify: (String) -> Unit = { message -> scope.launch { snackbar.showSnackbar(message) } }

    val logout: () -> Unit = {
        scope.launch {
            repository.logout()
            onLoggedOut()
        }
    }

    val offlineSince by repository.offlineSince.collectAsState()
    val appUpdate by repository.appUpdate.collectAsState()
    val emonevRequired by repository.emonevRequired.collectAsState()
    var emonevOpen by rememberSaveable { mutableStateOf(false) }
    val checkUpdate: () -> Unit = {
        scope.launch {
            val state = repository.checkAppVersion(force = true)
            when (state?.level) {
                null -> notify("Belum bisa memeriksa pembaruan. Periksa koneksi internet.")
                UpdateLevel.None -> notify("Aplikasi sudah versi terbaru.")
                else -> onStartUpdate(state.version.storeUrl)
            }
        }
    }

    LaunchedEffect(reload) {
        // Tampilkan salinan terakhir lebih dulu agar beranda tidak kosong saat server lambat atau offline (D62).
        if (me == null) me = repository.cachedMe()
        if (records == null) records = repository.cachedHistory()
        if (todayShift == null) todayShift = repository.cachedTodayShift()
        if (todayPlace == null) todayPlace = repository.cachedTodayPlace()
        loading = true
        error = null
        historyError = null
        try {
            me = repository.me()
            // Kegagalan riwayat tidak menghalangi presensi; tab Presensi menampilkan pesannya sendiri.
            try {
                records = repository.history()
                todayShift = repository.todayShift
                todayPlace = repository.todayPlace
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                historyError = e.toApiError().message
            }
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            val err = e.toApiError()
            // Keluar hanya bila server menolak sesi (refresh token dicabut atau kedaluwarsa, Session dikosongkan
            // Refresher). Internet putus atau server sibuk tidak membuat keluar (D62).
            if (!repository.loggedIn) {
                repository.logout()
                onLoggedOut()
            } else if (me != null) {
                notify(err.message ?: "Data belum bisa diperbarui.")
            } else {
                error = err.message
            }
        } finally {
            loading = false
        }
    }

    val current = me
    if (current == null) {
        StatusBarIcons(dark = true)
        if (error != null) {
            CenterMessage(title = "Data belum bisa dimuat", body = error, icon = Icons.Filled.Warning, tone = Tone.Warning) {
                PrimaryButton("Coba lagi", onClick = { reload++ })
                SecondaryButton("Keluar", onClick = logout)
            }
        } else {
            MainLoadingContent()
        }
        return
    }

    // Pengumuman dimuat saat aplikasi dibuka atau kembali dari latar belakang, lalu tiap 2 menit selama di
    // depan layar, karena notifikasi push belum ada. Tunda "Nanti saja" berakhir di sini. Efek ini berada di
    // atas halaman sub (Data pribadi, Ganti kata sandi) agar tetap berjalan walau halaman itu sedang dibuka.
    val canPayslip = "payslip:read" in current.permissions
    // Cek area kantor langsung (D76). Izin lokasi bisa diminta dari chip di kartu shift.
    val context = LocalContext.current
    var locationAsked by remember { mutableIntStateOf(0) }
    // Dihitung ulang setelah izin diminta dan setiap aplikasi kembali ke depan (izin bisa diubah di pengaturan).
    val locationGranted = remember(locationAsked) {
        ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED
    }
    val locationLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { ok ->
        locationAsked++
        if (ok && location != null) scope.launch { location.recent()?.let { areaFix = it } ?: run { areaReadFailed = true } }
    }
    val area: AreaStatus? = when {
        location == null || todayPlace == null -> null
        todayPlace?.mode == "wfa" -> AreaStatus.Anywhere
        todayPlace?.locations.isNullOrEmpty() -> null
        !locationGranted -> AreaStatus.NoPermission
        areaFix != null -> areaFix?.let { areaStatus(todayPlace, it.latitude, it.longitude) }
        areaReadFailed -> AreaStatus.Unavailable
        else -> AreaStatus.Checking
    }
    var currentTime by remember { mutableStateOf(ZonedDateTime.now(Wib)) }
    LifecycleResumeEffect(announcements) {
        currentTime = ZonedDateTime.now(Wib)
        if (captureNeedsRefresh) {
            captureNeedsRefresh = false
            reload++
        }
        postponed = emptySet()
        val job = scope.launch { announcements.poll() }
        val clockJob = scope.launch {
            while (true) {
                delay(30_000)
                currentTime = ZonedDateTime.now(Wib)
            }
        }
        // Slip baru terbit dicek setiap aplikasi kembali ke depan (belum ada notifikasi push, D68).
        if (canPayslip) payslips.refresh()
        notices.refresh()
        // Play Integrity dipanaskan agar presensi tidak menunggu lama (D76).
        scope.launch { repository.warmUpIntegrity() }
        locationAsked++
        // Posisi dibaca saat Beranda tampil lalu tiap 45 detik, hanya bila izin lokasi sudah ada (D76).
        val areaJob = scope.launch {
            while (location != null) {
                if (ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED) {
                    val fix = location.recent()
                    areaReadFailed = fix == null
                    if (fix != null) areaFix = fix
                }
                delay(45_000)
            }
        }
        onPauseOrDispose { job.cancel(); clockJob.cancel(); areaJob.cancel() }
    }

    // Foto profil diunduh sekali per versi (photo_updated_at) lalu dipakai Beranda, Profil, dan Data pribadi.
    var photo by remember { mutableStateOf<ImageBitmap?>(null) }
    LaunchedEffect(current.employeeId, current.hasPhoto, current.photoUpdatedAt) {
        photo = try {
            decodePhoto(repository.myPhoto(current))
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            null
        }
    }

    // Kata sandi awal lewat masa tenggang 2 hari: tetap masuk, tetapi hanya halaman ganti kata sandi yang
    // terbuka dan tidak bisa dilewati (D77). Selama masa tenggang Beranda menampilkan pengingat.
    if (passwordLocked(current, currentTime)) {
        BackHandler { /* tidak bisa kembali sebelum kata sandi diganti; pakai tombol Keluar */ }
        ChangePasswordScreen(repository, onBack = {}, onChanged = { reload++ }, required = true, onLogout = logout)
        return
    }

    // E-monev terbuka dan belum diisi (D80): Beranda dan presensi tetap jalan, kartu oranye menjadi slide
    // pertama, dan tab Pengajuan/Slip terkunci. Status juga dipicu bila server menjawab EMONEV_REQUIRED.
    val emonevPending = current.emonevPending || emonevRequired
    if (emonevOpen) {
        BackHandler { emonevOpen = false }
        EmonevScreen(
            repository,
            onDone = { emonevOpen = false; me = current.copy(emonevPending = false); reload++ },
            onBack = { emonevOpen = false },
        )
        return
    }

    when (sub) {
        SubPage.PersonalData -> {
            BackHandler { sub = null }
            PersonalDataScreen(repository, current, photo, onBack = { sub = null }, onUpdated = { me = it })
            return
        }
        SubPage.Children -> {
            BackHandler { sub = null }
            ChildrenScreen(repository) { sub = null }
            return
        }
        SubPage.Password -> {
            BackHandler { sub = null }
            ChangePasswordScreen(repository, onBack = { sub = null }, onChanged = { sub = null; reload++ })
            return
        }
        SubPage.EmonevResults -> {
            BackHandler { sub = null }
            EmonevResultsScreen(repository) { sub = null }
            return
        }
        SubPage.FontSize -> {
            BackHandler { sub = null }
            FontSizeContent(repository.prefs.fontSize, onPick = repository.prefs::updateFontSize, onBack = { sub = null })
            return
        }
        null -> Unit
    }

    val canApprove = "approval:act" in current.permissions
    // Data pengajuan dimuat bersama profil, lalu diperbarui setiap tab Pengajuan dibuka (lencana
    // persetujuan ikut segar tanpa notifikasi push).
    LaunchedEffect(reload, current.employeeId) {
        requests.refresh(canApprove)
        announcements.refresh()
        repository.refreshBranding()
    }
    LaunchedEffect(tab) {
        if (tab == MainTab.Requests) requests.refresh(canApprove)
        if (tab == MainTab.Payslip && canPayslip) payslips.refresh()
    }

    if (tab != MainTab.Home) BackHandler { tab = MainTab.Home }
    val now = currentTime
    val openLeave = openLeaveId?.let { id -> requests.data.leaves?.firstOrNull { it.id == id } }
    val openAnnouncement = openAnnouncementId?.let { id -> announcements.items?.firstOrNull { it.id == id } }
    val openPayslip = openPayslipId?.let { id -> payslips.items?.firstOrNull { it.id == id } }
    val onSubPage = openLeave != null || openAnnouncement != null || announcementList || viewing != null ||
        openPayslip != null || viewingSlip != null
    // Pop-up pengumuman muncul satu per satu saat aplikasi dibuka, di atas halaman tab. Yang belum dibaca
    // meminta "Sudah baca"; yang sudah dibaca dan punya tanggal berakhir muncul lagi sekali sehari dengan
    // tombol Tutup saja sampai berakhir (D54).
    val today = now.toLocalDate().toString()
    val popup = if (onSubPage || leaveForm || deciding != null || askLogout || emonevPending) null
    else nextPopup(announcements.items, postponed, today, repository.prefs::popupClosedOn)
    Box(Modifier.fillMaxSize()) {
        val shownFile = viewing
        val shownSlip = viewingSlip
        if (shownSlip != null) {
            BackHandler { viewingSlip = null }
            PayslipPdfScreen(repository, shownSlip, onBack = { viewingSlip = null })
        } else if (openPayslip != null) {
            BackHandler { openPayslipId = null }
            PayslipDetailScreen(
                repository = repository,
                summary = openPayslip,
                onBack = { openPayslipId = null },
                onOpened = { payslips.markRead(openPayslip.id) },
                onViewPdf = { viewingSlip = it },
                onMessage = notify,
            )
        } else if (shownFile != null || (openLeave == null && openAnnouncement != null)) {
            SharedTransitionLayout {
                AnimatedContent(targetState = shownFile != null, label = "detail pengumuman ke lampiran") { showAttachment ->
                    if (showAttachment) {
                        val file = viewing
                        if (file != null) {
                            BackHandler { viewing = null }
                            AttachmentViewerScreen(
                                repository = repository,
                                announcementId = file.first,
                                attachment = file.second,
                                onBack = { viewing = null },
                                sharedTransitionScope = this@SharedTransitionLayout,
                                animatedVisibilityScope = this@AnimatedContent,
                            )
                        }
                    } else {
                        val announcement = openAnnouncement
                        if (announcement != null) {
                            BackHandler { openAnnouncementId = null }
                            AnnouncementDetailScreen(
                                controller = announcements,
                                item = announcement,
                                onBack = { openAnnouncementId = null },
                                onMessage = notify,
                                onAttachment = { viewing = announcement.id to it },
                                sharedTransitionScope = this@SharedTransitionLayout,
                                animatedVisibilityScope = this@AnimatedContent,
                            )
                        }
                    }
                }
            }
        } else if (openLeave != null) {
            BackHandler { openLeaveId = null }
            LeaveDetailScreen(
                controller = requests,
                leave = openLeave,
                onBack = { openLeaveId = null },
                onMessage = { openLeaveId = null; notify(it) },
            )
        } else if (announcementList) {
            BackHandler { announcementList = false }
            AnnouncementListContent(announcements.items, onBack = { announcementList = false }, onOpen = { openAnnouncementId = it.id })
        } else CompositionLocalProvider(LocalMyPhoto provides photo) { MainTabs(
            tab = tab,
            onTab = { tab = it },
            me = current,
            records = records,
            todayShift = todayShift,
            area = area,
            onRequestLocation = { locationLauncher.launch(Manifest.permission.ACCESS_FINE_LOCATION) },
            historyError = historyError,
            now = now,
            refreshing = loading,
            crash = crash,
            onCopyCrash = { crash?.let { clipboard.setText(AnnotatedString(it)) } },
            onDismissCrash = onDismissCrash,
            onCapture = { purpose ->
                captureNeedsRefresh = true
                onCapture(purpose)
            },
            onRefresh = { if (!loading) reload++ },
            onPersonalData = { sub = SubPage.PersonalData },
            onChangePassword = { sub = SubPage.Password },
            onLogout = { askLogout = true },
            footer = repository.prefs.footer,
            offlineSince = offlineSince,
            update = appUpdate?.takeIf { it.level == UpdateLevel.Available }?.version,
            onUpdate = { appUpdate?.let { onStartUpdate(it.version.storeUrl) } },
            onCheckUpdate = checkUpdate,
            fontSize = repository.prefs.fontSize,
            onMessage = notify,
            onFontSize = { sub = SubPage.FontSize },
            onEmonevResults = { sub = SubPage.EmonevResults },
            emonevPending = emonevPending,
            onEmonev = { emonevOpen = true },
            requests = RequestsUi(
                data = requests.data,
                canApprove = canApprove,
                view = requestsView,
                onView = { requestsView = it },
                onNew = { leaveForm = true },
                onOpen = { openLeaveId = it.id },
                onDecide = { deciding = it },
                onRefresh = { requests.refresh(canApprove) },
            ),
            announcements = announcements.items.orEmpty(),
            onAnnouncement = { openAnnouncementId = it.id },
            onAnnouncements = { announcementList = true },
            onChildren = { sub = SubPage.Children },
            payslips = PayslipUi(
                enabled = canPayslip,
                items = payslips.items,
                error = payslips.error,
                loading = payslips.loading,
                onOpen = { openPayslipId = it.id },
                onRefresh = { payslips.refresh() },
            ),
            notifications = notices.unreadRequests,
            // Tunggu pop-up pengumuman selesai agar panduan tidak bertumpuk dengannya.
            showTour = repository.prefs.showHomeTour && popup == null && !passwordLocked(current, currentTime),
            onTourDone = { repository.prefs.finishHomeTour() },
            onTour = { repository.prefs.replayHomeTour(); tab = MainTab.Home },
            onNotification = {
                // Approver langsung ke kotak Persetujuan; pemohon ke daftar pengajuannya.
                notices.markRead(it.id)
                requestsView = if (it.type == "approval_pending" && canApprove) RequestsView.Inbox else RequestsView.Mine
                tab = MainTab.Requests
            },
        ) }
        if (popup != null) {
            val repeat = popup.readAt != null
            AnnouncementPopup(
                announcements,
                popup,
                onClose = { read ->
                    if (read || repeat) {
                        // Dicatat per hari agar tidak muncul lagi sampai besok.
                        repository.prefs.markPopupClosed(popup.id, today)
                        if (read) notify("Terima kasih, pengumuman ditandai sudah dibaca.")
                    }
                    postponed = postponed + popup.id
                },
                repeat = repeat,
                onAttachment = { viewing = popup.id to it },
            )
        }
        if (leaveForm) {
            LeaveFormSheet(
                controller = requests,
                today = now.toLocalDate(),
                onDismiss = { leaveForm = false },
                onSent = { leaveForm = false; requestsView = RequestsView.Mine; notify(it) },
            )
        }
        deciding?.let { d ->
            DecisionSheet(
                controller = requests,
                decision = d,
                onSwitch = { deciding = it },
                onDismiss = { deciding = null },
                onDone = { deciding = null; notify(it) },
            )
        }
        SnackbarHost(
            snackbar,
            Modifier.align(Alignment.BottomCenter).then(
                // glassBarSpace sudah termasuk navigation bar sistem.
                if (!onSubPage) Modifier.padding(bottom = glassBarSpace()) else Modifier.navigationBarsPadding().padding(bottom = 16.dp),
            ),
            snackbar = { data ->
                Snackbar(
                    data,
                    modifier = Modifier.padding(horizontal = 20.dp).shadow(16.dp, RoundedCornerShape(32.dp)),
                    shape = RoundedCornerShape(32.dp),
                    containerColor = Color.White.copy(alpha = 0.88f),
                    contentColor = Hc.Ink,
                )
            },
        )
        if (askLogout) {
            BackHandler { askLogout = false }
            FigmaPopup(
                icon = FigmaIcons.Logout,
                title = "Keluar dari aplikasi?",
                body = "Anda perlu masuk lagi dengan NIPY, email, atau nomor WA dan kata sandi untuk presensi berikutnya.",
                primary = "Ya, keluar",
                onPrimary = { askLogout = false; logout() },
                secondary = "Batal",
                onSecondary = { askLogout = false },
                danger = true,
            )
        }
    }
}

/** Isi tab tanpa jaringan, dipakai juga oleh tes screenshot. */
@Composable
fun MainTabs(
    tab: MainTab,
    onTab: (MainTab) -> Unit,
    me: Me,
    records: List<AttendanceRecord>?,
    todayShift: TodayShift? = null,
    area: AreaStatus? = null,
    onRequestLocation: () -> Unit = {},
    historyError: String?,
    now: ZonedDateTime,
    refreshing: Boolean,
    crash: String?,
    onCopyCrash: () -> Unit,
    onDismissCrash: () -> Unit,
    onCapture: (String) -> Unit,
    onRefresh: () -> Unit,
    onPersonalData: () -> Unit,
    onChangePassword: () -> Unit,
    onLogout: () -> Unit,
    requests: RequestsUi = RequestsUi(),
    announcements: List<MyAnnouncement> = emptyList(),
    onAnnouncement: (MyAnnouncement) -> Unit = {},
    onAnnouncements: () -> Unit = {},
    footer: String? = null,
    fontSize: FontSize = FontSize.Normal,
    onFontSize: () -> Unit = {},
    onEmonevResults: () -> Unit = {},
    /** E-monev belum dikirim (D80): pengajuan dan slip terkunci. */
    emonevPending: Boolean = false,
    onEmonev: () -> Unit = {},
    onChildren: () -> Unit = {},
    offlineSince: Long? = null,
    update: AppVersion? = null,
    onUpdate: () -> Unit = {},
    onCheckUpdate: (() -> Unit)? = null,
    payslips: PayslipUi = PayslipUi(),
    notifications: List<AppNotification> = emptyList(),
    onNotification: (AppNotification) -> Unit = {},
    onMessage: (String) -> Unit = {},
    showTour: Boolean = false,
    onTourDone: () -> Unit = {},
    /** Langkah awal panduan; hanya untuk gambar layar. */
    tourStartStep: Int = 0,
    onTour: () -> Unit = {},
) {
    // Isi tab menjadi sumber blur; bottom bar kaca mengambang di atasnya.
    val scope = rememberCoroutineScope()
    val haze = remember { HazeState() }
    val pagerState = rememberPagerState(initialPage = tab.ordinal, pageCount = { MainTab.entries.size })
    val view = LocalView.current
    var previousPage by remember { mutableIntStateOf(tab.ordinal) }
    var syncingTab by remember { mutableStateOf(false) }
    LaunchedEffect(tab) {
        if (pagerState.currentPage != tab.ordinal) {
            syncingTab = true
            pagerState.animateScrollToPage(tab.ordinal)
            syncingTab = false
        }
    }
    LaunchedEffect(pagerState.currentPage) {
        val selected = MainTab.entries[pagerState.currentPage]
        if (pagerState.currentPage != previousPage) {
            view.performHapticFeedback(android.view.HapticFeedbackConstants.CONTEXT_CLICK)
            previousPage = pagerState.currentPage
        }
        if (!syncingTab && selected != tab) onTab(selected)
    }
    val pending = if (requests.canApprove) requests.data.pending?.size ?: 0 else 0
    if (tab == MainTab.Profile || tab == MainTab.Payslip) SecureScreen()
    val tourTargets = remember { TourTargets() }
    Box(Modifier.fillMaxSize().ambientCanvas()) {
      CompositionLocalProvider(LocalTourTargets provides tourTargets) {
        Box(Modifier.fillMaxSize().hazeSource(haze)) {
          CompositionLocalProvider(
              LocalBottomBarSpace provides glassBarSpace(),
              LocalHazeState provides haze,
          ) {
            // Peralihan tab singkat agar perpindahan tidak terasa melompat (MASTER.md §10.2: minim animasi).
            HorizontalPager(
                state = pagerState,
                modifier = Modifier.fillMaxSize(),
                beyondViewportPageCount = 0,
                key = { MainTab.entries[it].name },
            ) { page ->
            val shown = MainTab.entries[page]
            when (shown) {
                MainTab.Home -> RefreshBox(refreshing, onRefresh, Modifier.fillMaxSize()) {
                    HomeContent(
                        me = me,
                        today = records?.firstOrNull { it.workDate == now.toLocalDate().toString() },
                        todayShift = todayShift,
                        area = area,
                        onRequestLocation = onRequestLocation,
                        now = now,
                        refreshing = refreshing,
                        crash = crash,
                        onCopyCrash = onCopyCrash,
                        onDismissCrash = onDismissCrash,
                        onCapture = onCapture,
                        onHistory = { onTab(MainTab.Attendance) },
                        onRefresh = onRefresh,
                        onLogout = onLogout,
                        pendingApprovals = pending,
                        onRequests = { requests.onView(RequestsView.Mine); onTab(MainTab.Requests) },
                        canApprove = requests.canApprove,
                        onApprovals = { requests.onView(RequestsView.Inbox); onTab(MainTab.Requests) },
                        onProfile = { onTab(MainTab.Profile) },
                        onPersonalData = onPersonalData,
                        onChildren = onChildren,
                        onChangePassword = onChangePassword,
                        announcements = announcements,
                        onAnnouncement = onAnnouncement,
                        onAnnouncements = onAnnouncements,
                        onPayslip = { onTab(MainTab.Payslip) },
                        newPayslip = payslips.items?.firstOrNull { it.unread }?.takeIf { payslips.enabled },
                        unreadPayslips = if (payslips.enabled) payslips.unread else 0,
                        onOpenPayslip = payslips.onOpen,
                        notifications = notifications,
                        onNotification = onNotification,
                        footer = footer,
                        offlineSince = offlineSince,
                        update = update,
                        onUpdate = onUpdate,
                        emonevPending = emonevPending,
                        onEmonev = onEmonev,
                    )
                }
                MainTab.Attendance -> RefreshBox(refreshing && records != null, onRefresh, Modifier.fillMaxSize()) {
                    AttendanceContent(me, records, historyError, now, onCapture, onRetry = onRefresh)
                }
                MainTab.Requests -> if (emonevPending) {
                    EmonevLockedContent("Pengajuan", "Cuti, izin, dan pengajuan lain", onEmonev)
                } else RequestsContent(requests, now)
                MainTab.Payslip -> {
                    if (emonevPending && payslips.enabled) {
                        EmonevLockedContent("Slip ubar", "Rincian ubar per periode", onEmonev)
                    } else if (payslips.enabled) {
                        RefreshBox(payslips.loading && payslips.items != null, payslips.onRefresh, Modifier.fillMaxSize()) {
                            PayslipListContent(payslips.items, payslips.error, onOpen = payslips.onOpen, onRetry = payslips.onRefresh)
                        }
                    } else {
                        ComingSoonContent(
                            title = "Slip ubar",
                            subtitle = "Rincian ubar per periode",
                            body = "Slip ubar tidak tersedia untuk akun ini.",
                        )
                    }
                }
                MainTab.Profile -> {
                    ProfileContent(
                        me = me,
                        version = BuildConfig.VERSION_NAME,
                        onBack = { onTab(MainTab.Home) },
                        onPersonalData = onPersonalData,
                        onChangePassword = onChangePassword,
                        onCheckUpdate = onCheckUpdate,
                        onLogout = onLogout,
                        fontSize = fontSize,
                        onFontSize = onFontSize,
                        footer = footer,
                        onChildren = onChildren,
                        onEmonevResults = onEmonevResults,
                        onMessage = onMessage,
                        onTour = onTour,
                    )
                }
            }
            }
          }
        }
        // Isi yang digulir tidak menembus jam dan ikon status bar.
        StatusBarScrim()
        GlassBottomBar(
            selected = tab,
            onSelect = onTab,
            hazeState = haze,
            modifier = Modifier.align(Alignment.BottomCenter),
            barModifier = Modifier.tourTarget(tourTargets, TourKeys.Nav, corner = 32.dp, pad = 6.dp),
            badges = mapOf(MainTab.Requests to pending, MainTab.Payslip to if (payslips.enabled) payslips.unread else 0),
            pageProgress = pagerState.currentPage + pagerState.currentPageOffsetFraction,
            onScrubDelta = { delta -> pagerState.dispatchRawDelta(delta * pagerState.layoutInfo.pageSize) },
            onScrubEnd = { scope.launch { pagerState.animateScrollToPage(pagerState.targetPage) } },
        )
      }
        // Panduan fitur setelah login pertama (D76), hanya di Beranda.
        if (showTour && tab == MainTab.Home && pagerState.currentPage == MainTab.Home.ordinal) {
            FeatureTour(tourTargets, onDone = onTourDone, startStep = tourStartStep)
        }
    }
}

/** Tab yang fiturnya belum tersedia di server (MASTER.md Fase 4 dan 5). */
@Composable
fun ComingSoonContent(title: String, subtitle: String, body: String) {
    Box(Modifier.fillMaxSize().background(Hc.Canvas)) {
        Column(
            Modifier.align(Alignment.TopCenter).statusBarsPadding().then(ContentWidth).padding(start = 16.dp, end = 16.dp, top = 8.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            PageHeader(title, subtitle)
            FigmaCard {
                SoftIconTile(FigmaIcons.NavReceipt, 56.dp)
                Text("Segera tersedia", style = figmaText(16, FontWeight.SemiBold))
                Text(body, style = figmaText(14, color = Hc.InkSoft, lineHeight = 1.5f))
            }
        }
    }
}

/** Layar ganti kata sandi dengan pemanggilan API. */
@Composable
fun ChangePasswordScreen(
    repository: Repository,
    onBack: () -> Unit,
    onChanged: () -> Unit,
    required: Boolean = false,
    onLogout: () -> Unit = {},
) {
    val scope = rememberCoroutineScope()
    var form by remember { mutableStateOf(PasswordForm()) }
    SecureScreen()
    ChangePasswordContent(
        form = form,
        onCurrent = { form = form.copy(current = it, error = null) },
        onNext = { form = form.copy(next = it, error = null) },
        onRepeat = { form = form.copy(repeat = it, error = null) },
        onSubmit = {
            if (!form.busy) {
                form = form.copy(busy = true, error = null)
                scope.launch {
                    form = try {
                        repository.changePassword(form.current, form.next)
                        form.copy(busy = false, done = true, current = "", next = "", repeat = "")
                    } catch (e: CancellationException) {
                        throw e
                    } catch (e: Exception) {
                        form.copy(busy = false, error = e.toApiError().message)
                    }
                }
            }
        },
        onBack = onBack,
        onFinished = onChanged,
        required = required,
        onLogout = onLogout,
    )
}

/** Data tab Slip untuk [MainTabs] (D68). */
data class PayslipUi(
    val enabled: Boolean = false,
    val items: List<PayslipSummary>? = null,
    val error: String? = null,
    val loading: Boolean = false,
    val onOpen: (PayslipSummary) -> Unit = {},
    val onRefresh: () -> Unit = {},
) {
    val unread: Int get() = items.orEmpty().count { it.unread }
}
