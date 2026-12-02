package id.albahjah.hris.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import id.albahjah.hris.R

/**
 * Ikon Beranda (D75) dari Font Awesome Free 6 Solid (ikon CC BY 4.0, font SIL OFL 1.1; salinan lisensi di
 * assets/licenses). Font dibundel di aplikasi, tidak dimuat dari internet.
 */
val FontAwesome = FontFamily(Font(R.font.fa_solid_900))

/** Kode glyph Font Awesome Solid yang dipakai aplikasi. */
object Fa {
    const val CalendarDays = "\uf073"
    const val ClipboardList = "\uf46d"
    const val CircleCheck = "\uf058"
    const val CircleXmark = "\uf057"
    const val SackDollar = "\uf81d"
    const val Bullhorn = "\uf0a1"
    const val Child = "\uf1ae"
    const val User = "\uf007"
    const val Lock = "\uf023"
    const val IdCard = "\uf2c2"
    const val Bell = "\uf0f3"
    const val Hourglass = "\uf252"
    const val Mobile = "\uf3cd"
    const val Forward = "\uf04e"
    const val ClockIn = "\uf2f6"
    const val ClockOut = "\uf2f5"
    const val LocationDot = "\uf3c5"
    const val House = "\uf015"
    const val Briefcase = "\uf0b1"
    const val HandPointer = "\uf25a"
    const val ArrowsLeftRight = "\uf07e"
    const val FaceSmile = "\uf118"
}

/** Satu glyph Font Awesome sebagai ikon; dekoratif, jadi dilewati pembaca layar. */
@Composable
fun FaGlyph(glyph: String, color: Color, size: Dp, modifier: Modifier = Modifier) {
    Text(
        glyph,
        modifier = modifier.clearAndSetSemantics {},
        style = TextStyle(fontFamily = FontAwesome, fontSize = with(LocalDensity.current) { size.toSp() }, lineHeight = 1.em, color = color, textAlign = TextAlign.Center),
    )
}

/**
 * Ikon dalam kotak berbingkai dengan latar lembut sewarna ikonnya, agar tampil sebagai ikon aplikasi yang rapi
 * seperti di aplikasi HRIS umumnya.
 */
@Composable
fun FaBox(
    glyph: String,
    tint: Color,
    modifier: Modifier = Modifier,
    size: Dp = 52.dp,
    background: Color = tint.copy(alpha = 0.10f),
    border: Color = tint.copy(alpha = 0.28f),
) {
    val shape = RoundedCornerShape(size * 0.3f)
    Box(
        modifier.size(size).clip(shape).background(background).border(1.dp, border, shape),
        contentAlignment = Alignment.Center,
    ) {
        FaGlyph(glyph, tint, size * 0.42f)
    }
}
