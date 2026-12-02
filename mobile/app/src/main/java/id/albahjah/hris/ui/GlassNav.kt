package id.albahjah.hris.ui

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.LargeTopAppBar
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.material3.TopAppBarScrollBehavior
import androidx.compose.runtime.Composable
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalInspectionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.unit.sp
import dev.chrisbanes.haze.HazeState
import dev.chrisbanes.haze.HazeStyle
import dev.chrisbanes.haze.HazeTint
import dev.chrisbanes.haze.hazeEffect

/** Tinggi kapsul bottom bar kaca dan jaraknya dari tepi bawah layar. */
private val BarHeight = 64.dp
private val BarMargin = 12.dp

/**
 * Ruang kosong di bawah isi tab agar baris terakhir tidak tertutup bottom bar yang mengambang.
 * Nol di luar [MainTabs]; layar lalu memakai tinggi navigation bar sistem.
 */
val LocalBottomBarSpace = compositionLocalOf { 0.dp }
val LocalHazeState = compositionLocalOf<HazeState?> { null }

private val HeaderGlassStyle = HazeStyle(
    backgroundColor = Hc.Canvas,
    tint = HazeTint(Color.White.copy(alpha = 0.72f)),
    blurRadius = 20.dp,
    noiseFactor = 0f,
    fallbackTint = HazeTint(Color.White.copy(alpha = 0.88f)),
)

/** Large title that collapses to a frosted sticky app bar as its scroll container moves. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CollapsingGlassHeader(title: String, scrollBehavior: TopAppBarScrollBehavior) {
    val haze = LocalHazeState.current
    LargeTopAppBar(
        title = { Text(title, style = figmaText(26, FontWeight.Bold, Hc.Ink)) },
        scrollBehavior = scrollBehavior,
        colors = TopAppBarDefaults.largeTopAppBarColors(
            containerColor = Color.Transparent,
            scrolledContainerColor = Color.White.copy(alpha = 0.72f),
        ),
        modifier = if (haze == null) Modifier else Modifier.hazeEffect(haze, HeaderGlassStyle) { },
    )
}

/** Jarak bawah untuk isi yang bisa digulir: di atas bottom bar kaca, atau di atas navigation bar sistem. */
@Composable
fun bottomContentSpace(extra: Dp = 0.dp): Dp {
    val bar = LocalBottomBarSpace.current
    return if (bar > 0.dp) maxOf(bar, 120.dp) + extra else maxOf(WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding(), 120.dp) + extra
}

/** Total ruang yang dipakai bottom bar dari tepi bawah layar, termasuk navigation bar sistem. */
@Composable
fun glassBarSpace(): Dp = BarHeight + BarMargin * 2 + WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()

// Putih hampir pekat dengan blur tipis di belakangnya: bersih seperti kartu, tetap terbaca di atas isi apa pun.
private val GlassStyle = HazeStyle(
    backgroundColor = Hc.Canvas,
    tint = HazeTint(Color.White.copy(alpha = 0.72f)),
    blurRadius = 20.dp,
    noiseFactor = 0f,
    fallbackTint = HazeTint(Color.White.copy(alpha = 0.97f)),
)

/**
 * Bottom bar kapsul putih mengambang dengan bayangan lembut (Soft UI). Tab aktif ditandai pil mint
 * yang bergeser dengan animasi singkat.
 */
@Composable
fun GlassBottomBar(
    selected: MainTab,
    onSelect: (MainTab) -> Unit,
    hazeState: HazeState,
    modifier: Modifier = Modifier,
    badges: Map<MainTab, Int> = emptyMap(),
    pageProgress: Float = selected.ordinal.toFloat(),
    onScrubDelta: (Float) -> Unit = {},
    onScrubEnd: () -> Unit = {},
    /** Modifier untuk pil bar itu sendiri (tanpa ruang tepi), mis. sasaran panduan fitur (D76). */
    barModifier: Modifier = Modifier,
) {
    val shape = RoundedCornerShape(BarHeight / 2)
    // Renderer pratinjau dan Paparazzi tidak mendukung RenderEffect; pakai tint pengganti di sana.
    val preview = LocalInspectionMode.current
    Box(
        modifier
            .fillMaxWidth()
            .navigationBarsPadding()
            .padding(horizontal = 20.dp, vertical = BarMargin),
        contentAlignment = Alignment.Center,
    ) {
        BoxWithConstraints(
            barModifier
                .widthIn(max = 480.dp)
                .fillMaxWidth()
                .height(BarHeight)
                .shadow(20.dp, shape, ambientColor = Hc.Shadow.copy(alpha = 0.06f), spotColor = Hc.Shadow.copy(alpha = 0.12f))
                .clip(shape)
                .border(1.dp, Color.White.copy(alpha = 0.85f), shape)
                .hazeEffect(hazeState, GlassStyle) { if (preview) blurEnabled = false }
                .pointerInput(Unit) {
                    val tabWidthPx = size.width.toFloat() / MainTab.entries.size
                    detectHorizontalDragGestures(
                        onHorizontalDrag = { change, amount ->
                            change.consume()
                            onScrubDelta(-amount / tabWidthPx)
                        },
                        onDragEnd = onScrubEnd,
                    )
                },
        ) {
            val itemWidth = maxWidth / MainTab.entries.size
            val progress = pageProgress.coerceIn(0f, MainTab.entries.lastIndex.toFloat())
            val stretch = (kotlin.math.abs(pageProgress - progress) + kotlin.math.abs(progress - selected.ordinal)).coerceAtMost(0.5f) * 20
            val indicatorWidth = itemWidth + stretch.dp
            val indicatorX = itemWidth * progress - stretch.dp / 2
            Box(
                Modifier
                    .offset(x = indicatorX)
                    .width(indicatorWidth)
                    .fillMaxHeight()
                    .padding(6.dp)
                    .clip(RoundedCornerShape(BarHeight / 2))
                    .background(Hc.BrandSoftStrong),
            )
            Row(Modifier.fillMaxSize(), verticalAlignment = Alignment.CenterVertically) {
                MainTab.entries.forEach { tab ->
                    GlassTabItem(tab, tab == selected, badges[tab] ?: 0, Modifier.weight(1f)) { onSelect(tab) }
                }
            }
        }
    }
}

@Composable
private fun GlassTabItem(tab: MainTab, active: Boolean, badge: Int, modifier: Modifier, onClick: () -> Unit) {
    val color by animateColorAsState(if (active) Hc.BrandDeep else Hc.InkSoft, tween(200), label = "warna tab")
    val iconSize by animateDpAsState(if (active) 24.dp else 22.dp, tween(220), label = "ukuran ikon tab")
    Column(
        modifier
            .fillMaxHeight()
            .clickable(
                interactionSource = remember { MutableInteractionSource() },
                indication = null,
                role = Role.Tab,
                onClick = onClick,
            )
            .semantics {
                contentDescription = if (badge > 0) "${tab.label}, $badge menunggu" else tab.label
                this.selected = active
            },
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Box {
            Icon(if (active) tab.selectedIcon else tab.icon, contentDescription = null, tint = color, modifier = Modifier.size(iconSize))
            if (badge > 0) CountPill(badge, Modifier.align(Alignment.TopEnd).offset(x = 10.dp, y = (-6).dp))
        }
        // Tinggi bar tetap, jadi label dibatasi 1,15x agar "Pengajuan" tidak terpotong di ukuran huruf besar.
        val scale = LocalDensity.current.fontScale
        val labelSize = 11f * minOf(scale, 1.15f) / scale
        Text(
            tab.label,
            style = figmaText(11, if (active) FontWeight.SemiBold else FontWeight.Medium, color).copy(fontSize = labelSize.sp, lineHeight = (labelSize + 3f).sp),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.padding(top = 3.dp, start = 2.dp, end = 2.dp),
        )
    }
}
