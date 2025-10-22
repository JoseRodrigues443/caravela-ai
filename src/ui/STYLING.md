# Caravela AI - UI Styling Guide

This document describes the styling system used in the Caravela AI Tauri application, which matches the branding from [caravela.io](https://caravela.io/).

## Brand Colors

### Caravela Blue
- **Default**: `#0A2342` - Deep navy blue (primary brand color)
- **Light**: `#1D3557` - Slightly lighter navy
- **Dark**: `#051D3B` - Darker navy

### Caravela Teal
- **Default**: `#2CA58D` - Vibrant teal (accent color)
- **Light**: `#34D1B6` - Brighter teal
- **Dark**: `#238F7A` - Deeper teal

## Usage in Tailwind

```tsx
// Text colors
<div className="text-caravela-blue">Blue text</div>
<div className="text-caravela-teal">Teal text</div>
<div className="text-caravela-blue-light">Light blue text</div>

// Background colors
<div className="bg-caravela-teal">Teal background</div>
<div className="bg-caravela-blue/20">Blue background at 20% opacity</div>

// Border colors
<div className="border-caravela-teal">Teal border</div>
```

## Custom Utilities

### Glass Morphism
```tsx
<div className="glass">
  {/* Creates a frosted glass effect with backdrop blur */}
</div>
```
- `bg-white/70 dark:bg-black/70`
- `backdrop-blur-xl`
- `border border-white/20 dark:border-white/10`

### Card Hover Effect
```tsx
<div className="card-hover">
  {/* Adds smooth hover animation with shadow and lift */}
</div>
```
- Transitions: all properties
- Hover: shadow-lg and -translate-y-1

### Text Gradient
```tsx
<span className="text-gradient">Caravela AI</span>
```
- Creates gradient from caravela-blue to caravela-teal
- Uses `bg-clip-text` for gradient text effect

## Animations

### Fade In Animations
- `animate-fadeIn` - Basic fade in
- `animate-fadeInDelay1` - Fade in with 0.2s delay
- `animate-fadeInDelay2` - Fade in with 0.4s delay
- `animate-fadeInDelay3` - Fade in with 0.6s delay
- `animate-fadeInLeft` - Fade in from left
- `animate-fadeInRight` - Fade in from right

### Other Animations
- `animate-float` - Smooth floating effect (3s infinite)
- `animate-pulse` - Pulse opacity effect (3s infinite)

## CSS Variables (HSL Format)

The app uses CSS variables for theming support:

### Light Theme
- `--primary`: Blue tones
- `--accent`: Teal tones
- `--background`: Light background (210 40% 98%)
- `--foreground`: Dark text (222.2 84% 4.9%)

### Dark Theme
- `--primary`: Light tones
- `--accent`: Teal tones (same as light)
- `--background`: Dark background (222.2 84% 4.9%)
- `--foreground`: Light text (210 40% 98%)

## Design System Components

### Cards
Use glass morphism for modern, floating card designs:
```tsx
<div className="glass rounded-lg p-4 card-hover">
  {/* Card content */}
</div>
```

### Buttons
Primary actions use Caravela teal:
```tsx
<button className="bg-caravela-teal hover:bg-caravela-teal-dark text-white rounded-lg px-4 py-2">
  Click me
</button>
```

### Status Badges
```tsx
<span className="bg-caravela-teal/20 text-caravela-teal rounded-full px-2 py-1 text-xs">
  Active
</span>
```

## Matching the Website

The Tauri UI now matches the website styling from [caravela.io](https://caravela.io/) with:
- ✅ Same brand colors (blue #0A2342, teal #2CA58D)
- ✅ Glass morphism effects
- ✅ Smooth animations and transitions
- ✅ Dark mode support
- ✅ Custom scrollbar styling
- ✅ Text gradient effects
- ✅ Card hover animations

## Files Updated

1. **tailwind.config.js** - Added Caravela brand colors and animations
2. **src/index.css** - Created with CSS variables and custom utilities
3. **src/App.tsx** - Updated to use brand colors throughout
4. **src/main.tsx** - Added index.css import
5. **postcss.config.js** - Created for Tailwind processing

## Development

To run the UI in development mode:
```bash
cd src/ui
npm run dev
```

To build for production:
```bash
cd src/ui
npm run build
```

## Browser Support

The styling uses modern CSS features:
- CSS Variables (HSL format)
- backdrop-filter (for glass effect)
- CSS Grid and Flexbox
- Custom scrollbar styling (WebKit)

All features are supported in modern browsers and Tauri's WebView.

