namespace Content.Client.Stylesheets.Palette;

/// <summary>
///     Stores all style palettes in one accessible location
/// </summary>
/// <remarks>
///     Technically not limited to only colors, can store like, standard padding amounts, and font sizes, maybe?
/// </remarks>
public static class Palettes
{
    // MilkyWay start: darker, grounded industrial deep-space UI palette
    public static readonly ColorPalette Navy = ColorPalette.FromHexBase("#394659", lightnessShift: 0.045f, chromaShift: 0.003f);
    public static readonly ColorPalette Cyan = ColorPalette.FromHexBase("#344e5e", lightnessShift: 0.045f, chromaShift: 0.003f);
    public static readonly ColorPalette Slate = ColorPalette.FromHexBase("#3b4048", lightnessShift: 0.045f);
    public static readonly ColorPalette Neutral = ColorPalette.FromHexBase("#45484f", lightnessShift: 0.045f);
    // MilkyWay end

    // status tones
    // MilkyWay start
    public static readonly ColorPalette Red = ColorPalette.FromHexBase("#a62b31", chromaShift: 0.015f);
    public static readonly ColorPalette Amber = ColorPalette.FromHexBase("#c28e34");
    public static readonly ColorPalette Green = ColorPalette.FromHexBase("#34784a");
    // MilkyWay end
    public static readonly StatusPalette Status = new([Red.Base, Amber.Base, Green.Base]);

    // highlight tones
    // MilkyWay start
    public static readonly ColorPalette Gold = ColorPalette.FromHexBase("#c49c52");
    public static readonly ColorPalette Maroon = ColorPalette.FromHexBase("#8c2233");
    // MilkyWay end

    // Intended to be used with `ModulateSelf` to darken / lighten something
    public static readonly ColorPalette AlphaModulate = ColorPalette.FromHexBase("#ffffff");

}
