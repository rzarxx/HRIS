package id.albahjah.hris.ui

import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.calculateCentroid
import androidx.compose.foundation.gestures.calculatePan
import androidx.compose.foundation.gestures.calculateZoom
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChanged
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.unit.IntSize

/** Batas perbesaran halaman PDF dan gambar lampiran. */
const val MAX_ZOOM = 5f

/** Perbesaran saat ketuk dua kali. */
const val DOUBLE_TAP_ZOOM = 2.5f

/**
 * Keadaan perbesaran satu halaman atau gambar: skala dan geseran dari titik tengah. Logikanya murni agar
 * bisa diuji tanpa layar. Geseran dibatasi supaya isi tidak keluar dari bingkainya.
 */
@Stable
class ZoomState {
    var scale by mutableFloatStateOf(1f)
        private set
    var offset by mutableStateOf(Offset.Zero)
        private set
    var size: IntSize = IntSize.Zero

    val zoomed: Boolean get() = scale > 1.01f

    /** Cubit dan geser: titik di bawah jari (centroid) tetap di tempatnya saat skala berubah. */
    fun transform(centroid: Offset, zoom: Float, pan: Offset) {
        val center = Offset(size.width / 2f, size.height / 2f)
        val next = (scale * zoom).coerceIn(1f, MAX_ZOOM)
        val moved = centroid + pan - center - (centroid - center - offset) * (next / scale)
        scale = next
        offset = clamp(moved)
    }

    /** Ketuk dua kali: perbesar ke titik yang diketuk, atau kembali ke ukuran normal. */
    fun toggle(at: Offset) {
        if (zoomed) {
            reset()
            return
        }
        val center = Offset(size.width / 2f, size.height / 2f)
        scale = DOUBLE_TAP_ZOOM
        offset = clamp((at - center) * (1f - DOUBLE_TAP_ZOOM))
    }

    fun reset() {
        scale = 1f
        offset = Offset.Zero
    }

    private fun clamp(o: Offset): Offset {
        val maxX = (scale - 1f) * size.width / 2f
        val maxY = (scale - 1f) * size.height / 2f
        return Offset(o.x.coerceIn(-maxX, maxX), o.y.coerceIn(-maxY, maxY))
    }
}

@Composable
fun rememberZoomState(key: Any?): ZoomState = remember(key) { ZoomState() }

/**
 * Cubit dua jari untuk memperbesar, ketuk dua kali untuk perbesar atau kembali, dan geser saat diperbesar.
 * Satu jari pada ukuran normal tidak ditangkap, jadi daftar halaman tetap bisa digulir.
 */
fun Modifier.zoomable(state: ZoomState): Modifier = this
    .onSizeChanged { state.size = it }
    .pointerInput(state) { detectTapGestures(onDoubleTap = { state.toggle(it) }) }
    .pointerInput(state) {
        awaitEachGesture {
            awaitFirstDown(requireUnconsumed = false)
            do {
                val event = awaitPointerEvent()
                val fingers = event.changes.count { it.pressed }
                val centroid = event.calculateCentroid(useCurrent = false)
                if ((fingers >= 2 || state.zoomed) && centroid != Offset.Unspecified) {
                    state.transform(centroid, event.calculateZoom(), event.calculatePan())
                    event.changes.forEach { if (it.positionChanged()) it.consume() }
                }
            } while (event.changes.any { it.pressed })
        }
    }
    .clipToBounds()
    .graphicsLayer {
        scaleX = state.scale
        scaleY = state.scale
        translationX = state.offset.x
        translationY = state.offset.y
    }
