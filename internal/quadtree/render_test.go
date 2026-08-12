package quadtree

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderCellDensityUsesMaxPopulation(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, SetPalette(DefaultPalette))
		SetDarkBackground(true)
	})
	require.NoError(t, SetPalette(PaletteHeat))
	SetDarkBackground(true)
	nColors := len(colors)

	t.Run("level 1 2x2 matches old ramp", func(t *testing.T) {
		n := Empty(1).Set(image.Pt(0, 0), 1)
		got := renderCell(n, 1)
		assert.Equal(t, 1*(nColors-1)/(1<<2), got.color)
	})

	t.Run("level 2 sparse stays cool", func(t *testing.T) {
		n := Empty(2).Set(image.Pt(0, 0), 1)
		got := renderCell(n, 2)
		// True density: 1/16 of max → index 1. Old ramp used /8 → index 2.
		assert.Equal(t, 1*(nColors-1)/(1<<4), got.color)
	})

	t.Run("level 2 packed 2x2 quadrant stays mid not hot", func(t *testing.T) {
		n := Empty(2)
		for y := range 2 {
			for x := range 2 {
				n = n.Set(image.Pt(x, y), 1)
			}
		}
		got := renderCell(n, 2)
		// 4/16 density → cool-mid. Old ramp treated this as 4/8 → much hotter.
		assert.Equal(t, 4*(nColors-1)/(1<<4), got.color)
		assert.Less(t, got.color, nColors/2)
	})

	t.Run("level 2 full block hits hot end", func(t *testing.T) {
		n := Empty(2)
		for y := -2; y < 2; y++ {
			for x := -2; x < 2; x++ {
				n = n.Set(image.Pt(x, y), 1)
			}
		}
		got := renderCell(n, 2)
		assert.Equal(t, nColors-1, got.color)
	})
}

func TestRenderZoom0UsesContaining2x2Density(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, SetPalette(DefaultPalette))
		SetDarkBackground(true)
	})
	require.NoError(t, SetPalette(PaletteHeat))
	SetDarkBackground(true)
	nColors := len(colors)

	t.Run("lone cell matches level-1 sparse", func(t *testing.T) {
		root := Empty(2).Set(image.Pt(0, 0), 1)
		leaf := root.Get(image.Pt(0, 0), 0)
		got := renderZoom0Cell(root, image.Pt(0, 0), leaf)
		assert.Equal(t, "██", got.str)
		assert.Equal(t, densityColorIndex(1, 1), got.color)
		assert.Equal(t, renderCell(root.Get(image.Pt(0, 0), 1), 1).color, got.color)
	})

	t.Run("full 2x2 paints all four cells hot", func(t *testing.T) {
		root := Empty(2)
		for y := range 2 {
			for x := range 2 {
				root = root.Set(image.Pt(x, y), 1)
			}
		}
		want := densityColorIndex(4, 1)
		assert.Equal(t, nColors-1, want)
		for y := range 2 {
			for x := range 2 {
				p := image.Pt(x, y)
				got := renderZoom0Cell(root, p, root.Get(p, 0))
				assert.Equal(t, want, got.color, "cell %v", p)
			}
		}
	})

	t.Run("half-filled 2x2 stays mid", func(t *testing.T) {
		root := Empty(2).Set(image.Pt(0, 0), 1).Set(image.Pt(1, 0), 1)
		want := densityColorIndex(2, 1)
		got := renderZoom0Cell(root, image.Pt(0, 0), root.Get(image.Pt(0, 0), 0))
		assert.Equal(t, want, got.color)
		assert.Equal(t, renderCell(root.Get(image.Pt(0, 0), 1), 1).color, got.color)
	})
}

func TestExpandStops(t *testing.T) {
	stops := [][3]uint8{
		{0, 0, 0},
		{100, 50, 0},
		{200, 100, 0},
	}
	out := expandStops(stops, 5)
	require.Len(t, out, 5)
	assert.Equal(t, [3]uint8{0, 0, 0}, out[0])
	assert.Equal(t, [3]uint8{200, 100, 0}, out[4])
	assert.Equal(t, [3]uint8{100, 50, 0}, out[2])
}

func TestSetPalette(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, SetPalette(DefaultPalette))
		SetDarkBackground(true)
	})

	require.NoError(t, SetPalette(PaletteHeat))
	assert.Equal(t, PaletteHeat, ActivePaletteName())
	SetDarkBackground(true)
	require.Len(t, colors, densityPaletteSize)

	require.NoError(t, SetPalette(PaletteGreyscale))
	assert.Equal(t, PaletteGreyscale, ActivePaletteName())
	SetDarkBackground(true)
	// 236..254 inclusive + default style
	require.Len(t, colors, 254-236+2)

	err := SetPalette("nope")
	require.Error(t, err)
	assert.Equal(t, PaletteGreyscale, ActivePaletteName())

	require.NoError(t, SetPalette(""))
	assert.Equal(t, PaletteHeat, ActivePaletteName())
}

func TestAllStopPalettesBuild(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, SetPalette(DefaultPalette))
		SetDarkBackground(true)
	})

	for _, name := range PaletteNames() {
		if name == PaletteGreyscale {
			continue
		}
		t.Run(name, func(t *testing.T) {
			require.NoError(t, SetPalette(name))
			SetDarkBackground(true)
			require.Len(t, colors, densityPaletteSize)
			darkFirst := colors[0].GetForeground()
			darkLast := colors[len(colors)-1].GetForeground()
			assert.NotEqual(t, darkFirst, darkLast)

			SetDarkBackground(false)
			require.Len(t, colors, densityPaletteSize)
			assert.NotEqual(t, colors[0].GetForeground(), colors[len(colors)-1].GetForeground())
		})
	}
}

func TestBuildColorsHeatAndGreyscale(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, SetPalette(DefaultPalette))
		SetDarkBackground(true)
	})

	require.NoError(t, SetPalette(PaletteHeat))
	SetDarkBackground(true)
	heatDarkFirst := colors[0].GetForeground()
	SetDarkBackground(false)
	heatLightFirst := colors[0].GetForeground()
	assert.NotEqual(t, heatDarkFirst, heatLightFirst)

	require.NoError(t, SetPalette(PaletteGreyscale))
	SetDarkBackground(true)
	greyDarkFirst := colors[0].GetForeground()
	SetDarkBackground(false)
	greyLightFirst := colors[0].GetForeground()
	assert.NotEqual(t, greyDarkFirst, greyLightFirst)
	assert.NotEqual(t, heatDarkFirst, greyDarkFirst)
}

func TestRgbHex(t *testing.T) {
	assert.Equal(t, "#0B1D51", rgbHex([3]uint8{11, 29, 81}))
	assert.Equal(t, "#DC141E", rgbHex([3]uint8{220, 20, 30}))
}

func TestCyclePalette(t *testing.T) {
	t.Cleanup(func() {
		require.NoError(t, SetPalette(DefaultPalette))
		SetDarkBackground(true)
	})

	require.NoError(t, SetPalette(PaletteHeat))
	assert.Equal(t, PaletteGreyscale, CyclePalette())
	assert.Equal(t, PaletteViridis, CyclePalette())

	require.NoError(t, SetPalette(PaletteCividis))
	assert.Equal(t, PaletteHeat, CyclePalette())
	assert.Equal(t, PaletteHeat, ActivePaletteName())
}
