---
name: The Gauge Grid
colors:
  surface: '#fbf9f4'
  surface-dim: '#dbdad5'
  surface-bright: '#fbf9f4'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f5f3ee'
  surface-container: '#f0eee9'
  surface-container-high: '#eae8e3'
  surface-container-highest: '#e4e2dd'
  on-surface: '#1b1c19'
  on-surface-variant: '#44474d'
  inverse-surface: '#30312e'
  inverse-on-surface: '#f2f1ec'
  outline: '#75777e'
  outline-variant: '#c5c6ce'
  surface-tint: '#505f79'
  primary: '#05152b'
  on-primary: '#ffffff'
  primary-container: '#1b2a41'
  on-primary-container: '#8291ad'
  inverse-primary: '#b8c7e5'
  secondary: '#9a4436'
  on-secondary: '#ffffff'
  secondary-container: '#ff9381'
  on-secondary-container: '#772a1e'
  tertiary: '#11170a'
  on-tertiary: '#ffffff'
  tertiary-container: '#262c1d'
  on-tertiary-container: '#8d9480'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#d5e3ff'
  primary-fixed-dim: '#b8c7e5'
  on-primary-fixed: '#0c1c32'
  on-primary-fixed-variant: '#394760'
  secondary-fixed: '#ffdad4'
  secondary-fixed-dim: '#ffb4a7'
  on-secondary-fixed: '#400200'
  on-secondary-fixed-variant: '#7b2d21'
  tertiary-fixed: '#dee5cf'
  tertiary-fixed-dim: '#c2c9b4'
  on-tertiary-fixed: '#171d10'
  on-tertiary-fixed-variant: '#424939'
  background: '#fbf9f4'
  on-background: '#1b1c19'
  surface-variant: '#e4e2dd'
typography:
  display-lg:
    fontFamily: Bricolage Grotesque
    fontSize: 48px
    fontWeight: '800'
    lineHeight: 56px
    letterSpacing: -0.02em
  display-lg-mobile:
    fontFamily: Bricolage Grotesque
    fontSize: 36px
    fontWeight: '800'
    lineHeight: 44px
    letterSpacing: -0.02em
  headline-md:
    fontFamily: Bricolage Grotesque
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 40px
  headline-sm:
    fontFamily: Bricolage Grotesque
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
  body-lg:
    fontFamily: Plus Jakarta Sans
    fontSize: 18px
    fontWeight: '400'
    lineHeight: 28px
  body-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 24px
  label-bold:
    fontFamily: Plus Jakarta Sans
    fontSize: 14px
    fontWeight: '700'
    lineHeight: 20px
    letterSpacing: 0.05em
  label-sm:
    fontFamily: Plus Jakarta Sans
    fontSize: 12px
    fontWeight: '500'
    lineHeight: 16px
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  base: 8px
  xs: 4px
  sm: 12px
  md: 24px
  lg: 48px
  xl: 80px
  gutter: 24px
  margin-mobile: 16px
  margin-desktop: 64px
---

## Brand & Style
The design system is built on the tactile precision of artisanal knitting. It balances the structural rigor of a knitting gauge with the organic softness of high-quality yarn. The brand personality is grounded, authentic, and meticulous, targeting an audience that values slow fashion and Indonesian craftsmanship.

The visual style is **Tactile Modernism**. It avoids the clichés of "minimalist luxury" by leaning into functional aesthetics—using structural dividers, stitch-inspired motifs, and high-readability layouts. The UI should evoke the warmth of a handmade garment while maintaining the efficiency of a high-end digital storefront.

## Colors
The palette is derived from natural yarn dye lots, providing a grounded and earthy atmosphere without feeling dated.

- **Wool White (#F9F7F2):** The primary canvas. Use this for all backgrounds to maintain a bright, airy, yet warm feel.
- **Deep Indigo (#1B2A41):** Used for primary typography and structural elements. It provides a more sophisticated contrast than pure black.
- **Raw Flax (#D6C7A1):** A secondary neutral for borders, dividers, and the "Stitch Grid" motif.
- **Burnt Henna (#8E3B2E):** The primary action color, used for CTA buttons and critical highlights.
- **Sage Thread (#7D8471):** Used for secondary accents, category labels, or success states.

## Typography
The typography pairing reflects the "Gauge Grid" narrative:
- **Bricolage Grotesque** serves as the display face. Its idiosyncratic, slightly rounded forms mimic the loops and tension of a knitted stitch, providing a distinctive artisanal character.
- **Plus Jakarta Sans** provides a clean, modern, and highly legible counterpoint for body text and navigation. Its soft geometry ensures it feels approachable rather than sterile.

For mobile, reduce display sizes but maintain the tight tracking to preserve the "knitted" density of the headlines.

## Layout & Spacing
The design system utilizes a **12-column fluid grid** for desktop and a **4-column grid** for mobile. 

The "Stitch Grid" is the core layout principle. Use a 24px (3x base) rhythm for vertical spacing between sections. 
- **The Stitch Divider:** Instead of solid lines, use 1px dotted lines (Raw Flax) or small "v" tick marks to separate content areas, referencing knitting patterns.
- **Product Focus:** Content should be allowed to breathe with generous margins (64px on desktop) to ensure the textures of the knitwear photography remain the focus.

## Elevation & Depth
This design system avoids heavy shadows, opting instead for **Tonal Layering** and **Structural Outlines**.

- **Surfaces:** Use subtle shifts between Wool White (#F9F7F2) and a slightly darker tint of Raw Flax for container backgrounds.
- **Depth:** Instead of elevation through shadows, use 1px borders in Raw Flax to define containers. 
- **Interactivity:** On hover, buttons and cards should transition with a soft "squeeze" effect (slight scale down) rather than a shadow lift, mimicking the physical compression of wool.

## Shapes
Shapes are intentionally soft to mirror the nature of the product. 
- **Standard Radius:** 12px for small components like input fields and small buttons.
- **Large Radius (rounded-lg):** 24px for product cards and main containers.
- **Pill (rounded-full):** Used exclusively for status chips (e.g., "In Stock", "New Arrival").

Avoid sharp corners entirely; every container should feel "finished" and soft to the touch.

## Components
### Buttons
- **Primary Action (Pesan via WhatsApp):** Burnt Henna (#8E3B2E) background, Wool White text. Substantial height (56px) with a 12px border radius.
- **Secondary Action:** Deep Indigo (#1B2A41) outline, 2px stroke, with centered text.

### Product Cards
- **Visuals:** Cards must be texture-forward. Use 24px corner radius.
- **Content:** The product title in Bricolage Grotesque, price in Plus Jakarta Sans. 
- **Overlay:** A subtle "Gauge" mark in the corner (e.g., "12gg") to denote the knit density.

### Chips & Tags
- Use Sage Thread (#7D8471) for sustainability-related tags or material info (e.g., "100% Merino"). 
- Backgrounds should be low-opacity versions of the tag color to keep them from competing with product images.

### Input Fields
- Underlined style with a 1px Raw Flax stroke or a fully enclosed box with 12px radius. 
- Focus state should use a 2px Deep Indigo stroke.

### Stitch Motif
- A repeating pattern of small dots or "x" marks can be used as a background for "About" sections or as a header decorative element to reinforce the brand narrative.