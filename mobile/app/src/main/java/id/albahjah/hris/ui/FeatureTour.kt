package id.albahjah.hris.ui

import android.os.Build
import android.view.HapticFeedbackConstants
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.VectorConverter
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.Stable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateMapOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

/**
 * Panduan fitur setelah login pertama (D76): sorotan bertahap di Beranda agar Pejuang langsung paham alur
 * presensi, pembaruan, layanan, dan pindah menu. Tampil sekali per HP; bisa diulang dari Profil.
 */
@Stable
class TourTargets {
    internal val rects = mutableStateMapOf<String, Rect>()
    /** Sudut dan jarak sorotan per sasaran, agar sorotan mengikuti bentuk elemennya. */
    internal val shapes = mutableStateMapOf<String, Pair<Dp, Dp>>()

    /** Menggulir Beranda agar sasaran terlihat; diisi oleh Beranda. */
    var scrollBy: (suspend (Float) -> Unit)? = null
}

val LocalTourTargets = compositionLocalOf<TourTargets?> { null }

/**
 * Menandai elemen yang bisa disorot panduan. [corner] adalah sudut elemen dan [pad] jarak sorotan dari
 * tepinya; sudut sorotan = [corner] + [pad] agar garisnya sejajar dengan bentuk elemen.
 */
fun Modifier.tourTarget(targets: TourTargets?, key: String, corner: Dp = 24.dp, pad: Dp = 8.dp): Modifier =
    if (targets == null) {
        this
    } else {
        onGloballyPositioned {
            targets.rects[key] = it.boundsInRoot()
            targets.shapes[key] = corner to pad
        }
    }

object TourKeys {
    const val Shift = "shift"
    const val Bell = "bell"
    const val Services = "services"
    const val Nav = "nav"
}

private data class TourStep(val key: String?, val glyph: String, val title: String, val body: String)

private val steps = listOf(
    TourStep(
        null, Fa.FaceSmile, "Selamat datang di HRIS Pejuang",
        "Kenali alurnya dalam 30 detik: presensi, pembaruan, layanan, dan pindah menu.",
    ),
    TourStep(
        TourKeys.Shift, Fa.ClockIn, "Presensi cukup satu ketukan",
        "Lihat jam shift dan status area kantor di sini. Ketuk Masuk saat tiba dan Pulang saat selesai; wajah dan lokasi diverifikasi otomatis.",
    ),
    TourStep(
        TourKeys.Bell, Fa.Bell, "Pembaruan langsung terlihat",
        "Cuti disetujui, ubar terbit, atau pengumuman baru muncul sebagai kartu yang bisa digeser di Beranda.",
    ),
    TourStep(
        TourKeys.Services, Fa.ClipboardList, "Semua layanan di satu tempat",
        "Ajukan cuti dan izin, lihat slip ubar, baca pengumuman, dan perbarui data pribadi dari sini.",
    ),
    TourStep(
        TourKeys.Nav, Fa.ArrowsLeftRight, "Geser untuk pindah menu",
        "Geser layar ke kiri atau kanan untuk berpindah antara Beranda, Presensi, Pengajuan, Slip ubar, dan Profil.",
    ),
)

@Composable
fun FeatureTour(targets: TourTargets, onDone: () -> Unit, startStep: Int = 0) {
    var index by remember { mutableIntStateOf(startStep.coerceIn(0, steps.lastIndex)) }
    val step = steps[index]
    val view = LocalView.current
    val density = LocalDensity.current

    // Gulir Beranda bila sasaran berada di luar layar, lalu getar ringan di setiap langkah.
    LaunchedEffect(index) {
        view.performHapticFeedback(if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) HapticFeedbackConstants.CLOCK_TICK else HapticFeedbackConstants.VIRTUAL_KEY)
        val rect = step.key?.let { targets.rects[it] } ?: return@LaunchedEffect
        val screen = view.height.toFloat()
        if (step.key != TourKeys.Nav && (rect.bottom > screen * 0.62f || rect.top < 0f)) {
            targets.scrollBy?.invoke(rect.top - screen * 0.18f)
        }
    }

    // Posisi lapisan panduan di layar; sasaran diukur dari akar, jadi dikurangi posisi ini agar presisi.
    var origin by remember { mutableStateOf(Offset.Zero) }
    // Sorotan pertama langsung di tempatnya; animasi hanya saat berpindah langkah.
    val spot = remember { Animatable(Rect.Zero, Rect.VectorConverter) }
    val spotCorner = remember { Animatable(0f) }
    var placed by remember { mutableStateOf(false) }

    BoxWithConstraints(
        Modifier.fillMaxSize()
            .onGloballyPositioned { origin = it.boundsInRoot().topLeft }
            // Ketukan di luar kartu tidak diteruskan ke Beranda selama panduan tampil.
            .clickable(interactionSource = remember { MutableInteractionSource() }, indication = null) {},
    ) {
        val full = with(density) { Rect(0f, 0f, maxWidth.toPx(), maxHeight.toPx()) }
        val target = step.key?.let { targets.rects[it] }?.translate(-origin)
        val (cornerDp, padDp) = step.key?.let { targets.shapes[it] } ?: (24.dp to 8.dp)
        val pad = with(density) { padDp.toPx() }
        val holeCorner = with(density) { (cornerDp + padDp).toPx() }
        val hole = target?.let { Rect(it.left - pad, it.top - pad, it.right + pad, it.bottom + pad) }
        LaunchedEffect(hole, holeCorner) {
            if (hole == null) return@LaunchedEffect
            if (!placed) {
                spot.snapTo(hole)
                spotCorner.snapTo(holeCorner)
                placed = true
            } else {
                launch { spotCorner.animateTo(holeCorner, tween(380)) }
                spot.animateTo(hole, tween(380))
            }
        }
        // Sebelum efek berjalan (frame pertama), pakai ukuran sebenarnya agar tidak ada lompatan.
        val animated = if (placed) spot.value else hole
        val cornerPx = if (placed) spotCorner.value else holeCorner
        val pulse = rememberInfiniteTransition(label = "denyut sorotan")
        val ring by pulse.animateFloat(0f, 1f, infiniteRepeatable(tween(1300), RepeatMode.Restart), label = "cincin")

        Canvas(Modifier.fillMaxSize().graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }) {
            drawRect(Color(0xCC04140F))
            if (animated != null && hole != null) {
                val corner = CornerRadius(cornerPx)
                drawRoundRect(Color.Black, animated.topLeft, animated.size, corner, blendMode = BlendMode.Clear)
                val grow = 10.dp.toPx() * ring
                drawRoundRect(
                    Color.White.copy(alpha = (1f - ring) * 0.7f),
                    Offset(animated.left - grow, animated.top - grow),
                    Size(animated.width + grow * 2, animated.height + grow * 2),
                    CornerRadius(cornerPx + grow),
                    style = Stroke(2.dp.toPx()),
                )
            }
        }

        // Kartu penjelasan di bawah sasaran bila muat, selain itu di atasnya; tanpa sasaran agak ke atas tengah.
        val placeBelow = target == null || target.bottom < full.height * 0.55f
        val gap = with(density) {
            when {
                target == null -> (full.height * 0.3f).toDp()
                placeBelow -> (target.bottom + pad * 3).toDp()
                else -> (full.height - target.top + pad * 3).toDp()
            }
        }
        Box(
            Modifier.fillMaxSize().padding(horizontal = 16.dp)
                .padding(top = if (placeBelow) gap else 0.dp, bottom = if (placeBelow) 0.dp else gap),
            contentAlignment = if (placeBelow) Alignment.TopCenter else Alignment.BottomCenter,
        ) {
            AnimatedContent(targetState = index, label = "langkah panduan", modifier = Modifier.widthIn(max = 520.dp).fillMaxWidth()) { shown ->
                TourCard(
                    step = steps[shown],
                    index = shown,
                    onNext = { if (shown == steps.lastIndex) onDone() else index = shown + 1 },
                    onSkip = onDone,
                )
            }
        }
    }
}

@Composable
private fun TourCard(step: TourStep, index: Int, onNext: () -> Unit, onSkip: () -> Unit) {
    val last = index == steps.lastIndex
    Column(
        Modifier.fillMaxWidth().softShadow(CardShape, 18.dp).clip(CardShape).background(Hc.Surface).padding(18.dp)
            .semantics { liveRegion = LiveRegionMode.Polite },
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            FaBox(step.glyph, Hc.BrandDeep, size = 46.dp)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(step.title, style = figmaText(16, FontWeight.Bold, Hc.Ink, lineHeight = 1.25f))
                Text(step.body, style = figmaText(13, color = Hc.InkSoft, lineHeight = 1.45f))
            }
        }
        if (step.key == TourKeys.Nav) SwipeHint()
        Row(verticalAlignment = Alignment.CenterVertically) {
            Row(Modifier.weight(1f), horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                steps.indices.forEach { i ->
                    val w by animateFloatAsState(if (i == index) 18f else 6f, label = "titik panduan")
                    Box(Modifier.height(6.dp).width(w.dp).clip(CircleShape).background(if (i == index) Hc.Brand else Hc.Line))
                }
            }
            if (!last) {
                Text(
                    "Lewati",
                    style = figmaText(13, FontWeight.SemiBold, Hc.InkSoft),
                    modifier = Modifier.clip(RoundedCornerShape(10.dp)).clickable(onClick = onSkip).padding(horizontal = 10.dp, vertical = 8.dp),
                )
            }
            Text(
                if (last) "Mulai sekarang" else if (index == 0) "Mulai panduan" else "Lanjut",
                style = figmaText(13, FontWeight.Bold, Color.White),
                modifier = Modifier.clip(RoundedCornerShape(50)).background(Hc.BrandDeep).clickable(onClick = onNext)
                    .padding(horizontal = 16.dp, vertical = 9.dp),
            )
        }
    }
}

/** Tangan yang bergeser kiri-kanan sebagai contoh gerakan pindah menu. */
@Composable
private fun SwipeHint() {
    val move = rememberInfiniteTransition(label = "contoh geser")
    val x by move.animateFloat(-1f, 1f, infiniteRepeatable(tween(1100), RepeatMode.Reverse), label = "geser")
    Box(Modifier.fillMaxWidth().height(36.dp).clip(RoundedCornerShape(14.dp)).background(Hc.BrandSoft), contentAlignment = Alignment.Center) {
        FaGlyph(Fa.HandPointer, Hc.BrandDeep, 18.dp, Modifier.offset { IntOffset((x * 48.dp.toPx()).roundToInt(), 0) })
    }
}
