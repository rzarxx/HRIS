package id.albahjah.hris.ui

import android.view.HapticFeedbackConstants
import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.fadeIn
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.launch

private data class IntroSlide(
    val eyebrow: String,
    val title: String,
    val description: String,
    val icon: ImageVector,
    val accent: Color,
    val previewTitle: String,
    val previewDetail: String,
    val previewStatus: String,
    val action: String,
)

private val introSlides = listOf(
    IntroSlide(
        eyebrow = "PRESENSI YANG TERJAGA",
        title = "Mulai hari kerja dengan tenang",
        description = "Catat kehadiran lewat alur yang memeriksa perangkat, lokasi, dan verifikasi wajah sesuai kebijakan kantor.",
        icon = FigmaIcons.NavCalendar,
        accent = Hc.Brand,
        previewTitle = "Presensi hari ini",
        previewDetail = "Lokasi dan identitas diperiksa",
        previewStatus = "SIAP",
        action = "Mulai presensi",
    ),
    IntroSlide(
        eyebrow = "PENGAJUAN LEBIH JELAS",
        title = "Ajukan dan pantau dalam satu tempat",
        description = "Kirim pengajuan cuti atau izin, lalu ikuti status dan proses persetujuannya tanpa kehilangan konteks.",
        icon = FigmaIcons.NavNote,
        accent = Color(0xFF2563EB),
        previewTitle = "Cuti tahunan",
        previewDetail = "12 sampai 14 Desember, 3 hari",
        previewStatus = "DIPROSES",
        action = "Lihat pengajuan",
    ),
    IntroSlide(
        eyebrow = "INFORMASI TETAP TERHUBUNG",
        title = "Pengumuman penting tidak terlewat",
        description = "Baca informasi terbaru dari kantor dan buka lampiran langsung dari aplikasi.",
        icon = FigmaIcons.MessageText,
        accent = Color(0xFF7C3AED),
        previewTitle = "Informasi pekan ini",
        previewDetail = "Jadwal kegiatan dan pengumuman",
        previewStatus = "BARU",
        action = "Baca pengumuman",
    ),
    IntroSlide(
        eyebrow = "SLIP UBAR DENGAN PRIVASI",
        title = "Rincian ubar mudah diperiksa",
        description = "Tinjau rincian slip dan periode pembayaran. Nilai dapat disembunyikan saat layar sedang dilihat orang lain.",
        icon = FigmaIcons.NavReceipt,
        accent = Color(0xFF0F766E),
        previewTitle = "Slip ubar November",
        previewDetail = "Rincian tersimpan dengan aman",
        previewStatus = "TERSEDIA",
        action = "Lihat slip ubar",
    ),
)

/** Pengenalan fitur yang muncul sekali pada instalasi pertama. */
@Composable
fun IntroductionScreen(onFinish: () -> Unit) {
    val pagerState = rememberPagerState(pageCount = { introSlides.size })
    val scope = rememberCoroutineScope()
    val view = LocalView.current
    val page = pagerState.currentPage

    BackHandler(enabled = page > 0) {
        scope.launch { pagerState.animateScrollToPage(page - 1) }
    }
    LaunchedEffect(page) {
        if (page > 0) view.performHapticFeedback(HapticFeedbackConstants.CONTEXT_CLICK)
    }

    Column(
        Modifier
            .fillMaxSize()
            .ambientCanvas()
            .statusBarsPadding()
            .navigationBarsPadding()
            .padding(horizontal = 24.dp),
    ) {
        Row(
            Modifier.fillMaxWidth().height(52.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                AppLogo(size = 34.dp)
                Column {
                    Text("HRIS", style = figmaText(14, FontWeight.Bold, Hc.Ink))
                    Text("PEJUANG", style = figmaText(9, FontWeight.SemiBold, Hc.InkMuted, tracking = 1.1f))
                }
            }
            Text(
                text = "Lewati",
                modifier = Modifier
                    .clip(CircleShape)
                    .clickable {
                        view.performHapticFeedback(HapticFeedbackConstants.CONTEXT_CLICK)
                        onFinish()
                    }
                    .padding(horizontal = 16.dp, vertical = 10.dp)
                    .semantics {
                        role = Role.Button
                        contentDescription = "Lewati pengenalan fitur"
                    },
                style = figmaText(13, FontWeight.SemiBold, Hc.InkSoft),
            )
        }

        HorizontalPager(
            state = pagerState,
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(horizontal = 0.dp),
            pageSpacing = 12.dp,
        ) { index ->
            IntroSlidePage(introSlides[index])
        }

        Row(
            Modifier
                .fillMaxWidth()
                .padding(top = 10.dp, bottom = 22.dp)
                .semantics { contentDescription = "Halaman ${page + 1} dari ${introSlides.size}" },
            horizontalArrangement = Arrangement.Center,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            introSlides.indices.forEach { index ->
                val width by animateDpAsState(
                    targetValue = if (index == page) 24.dp else 7.dp,
                    animationSpec = spring(dampingRatio = Spring.DampingRatioNoBouncy, stiffness = Spring.StiffnessMedium),
                    label = "lebar indikator intro $index",
                )
                Box(
                    Modifier
                        .padding(horizontal = 4.dp)
                        .size(width = width, height = 7.dp)
                        .clip(CircleShape)
                        .background(if (index == page) Hc.Brand else Hc.Line),
                )
            }
        }

        FigmaPrimaryButton(
            text = if (page == introSlides.lastIndex) "Mulai gunakan aplikasi" else "Lanjut",
            onClick = {
                view.performHapticFeedback(HapticFeedbackConstants.CONTEXT_CLICK)
                if (page == introSlides.lastIndex) onFinish()
                else scope.launch { pagerState.animateScrollToPage(page + 1) }
            },
            modifier = Modifier.padding(bottom = 16.dp),
        )
    }
}

@Composable
private fun IntroSlidePage(slide: IntroSlide) {
    Column(
        Modifier.fillMaxSize().padding(bottom = 10.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        AnimatedVisibility(
            visible = true,
            enter = fadeIn(tween(360)) + slideInVertically(tween(380)) { it / 14 },
        ) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                IntroArtwork(slide)
                Spacer(Modifier.height(22.dp))
                Text(
                    slide.eyebrow,
                    style = figmaText(10, FontWeight.Bold, slide.accent, tracking = 1.15f),
                    textAlign = TextAlign.Center,
                )
                Spacer(Modifier.height(8.dp))
                Text(
                    slide.title,
                    style = figmaText(25, FontWeight.Bold, Hc.Ink, lineHeight = 1.18f, tracking = -0.5f),
                    textAlign = TextAlign.Center,
                )
                Spacer(Modifier.height(10.dp))
                Text(
                    slide.description,
                    style = figmaText(14, color = Hc.InkSoft, lineHeight = 1.52f),
                    textAlign = TextAlign.Center,
                    modifier = Modifier.padding(horizontal = 8.dp),
                )
            }
        }
    }
}

@Composable
private fun IntroArtwork(slide: IntroSlide) {
    Box(
        Modifier.fillMaxWidth().height(222.dp),
        contentAlignment = Alignment.Center,
    ) {
        Box(
            Modifier
                .size(196.dp)
                .clip(CircleShape)
                .background(slide.accent.copy(alpha = 0.07f)),
        )
        Surface(
            Modifier.fillMaxWidth().padding(horizontal = 14.dp),
            shape = CardShape,
            color = Hc.Surface.copy(alpha = 0.97f),
            shadowElevation = 14.dp,
        ) {
            Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Box(
                        Modifier
                            .size(46.dp)
                            .clip(ControlShape)
                            .background(slide.accent.copy(alpha = 0.1f)),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(slide.icon, contentDescription = null, tint = slide.accent, modifier = Modifier.size(23.dp))
                    }
                    Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text(slide.previewTitle, style = figmaText(14, FontWeight.SemiBold, Hc.Ink))
                        Text(slide.previewDetail, style = figmaText(11, color = Hc.InkSoft, lineHeight = 1.35f))
                    }
                    Text(
                        slide.previewStatus,
                        modifier = Modifier
                            .clip(CircleShape)
                            .background(slide.accent.copy(alpha = 0.1f))
                            .padding(horizontal = 9.dp, vertical = 6.dp),
                        style = figmaText(8, FontWeight.Bold, slide.accent, tracking = 0.3f),
                    )
                }
                Box(Modifier.fillMaxWidth().height(1.dp).background(Hc.Line))
                Row(
                    Modifier
                        .fillMaxWidth()
                        .clip(ControlShape)
                        .background(slide.accent.copy(alpha = 0.1f))
                        .padding(horizontal = 14.dp, vertical = 12.dp),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(slide.action, style = figmaText(12, FontWeight.SemiBold, slide.accent))
                }
            }
        }
        Box(
            Modifier
                .align(Alignment.TopEnd)
                .padding(end = 14.dp, top = 12.dp)
                .size(14.dp)
                .clip(CircleShape)
                .background(slide.accent.copy(alpha = 0.24f))
                .border(3.dp, Hc.Canvas, CircleShape),
        )
    }
}
