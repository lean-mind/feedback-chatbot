<script setup lang="ts">
const { framed = true } = defineProps<{ framed?: boolean }>()
</script>

<template>
  <!--
    Sirviendo Código mascot: a robot waiter made of graph nodes that serves code (</>).
    The figure uses currentColor; eyes and the </> glyph use --mascot-detail, which the
    container sets to its own background token so they read as cut-outs.
  -->
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 120 120"
    fill="none"
    stroke="currentColor"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
    focusable="false"
    data-testid="serving-code-mascot"
  >
    <circle v-if="framed" cx="60" cy="60" r="56" stroke-width="4" />

    <!-- Body: a graph of connected nodes. -->
    <g stroke-width="3.2">
      <path d="M60 70 L42 52 M60 70 L86 78 M60 70 L46 92 M60 70 L74 98 M86 78 L74 98" />
      <path d="M76 55 L64 64" />
      <path d="M42 52 L35 36" />
      <path d="M29 33 L35 37 L41 31" />
    </g>
    <g fill="currentColor" stroke="none">
      <circle cx="60" cy="70" r="12" />
      <circle cx="42" cy="52" r="4.5" />
      <circle cx="86" cy="78" r="6" />
      <circle cx="46" cy="92" r="6.5" />
      <circle cx="74" cy="98" r="5" />
    </g>

    <!-- Head: a round robot dome with an antenna and a side bolt. -->
    <g transform="translate(80 40) rotate(10)">
      <path
        d="M-18 6 a18 16 0 0 1 36 0 v4 a4 4 0 0 1 -4 4 h-28 a4 4 0 0 1 -4 -4 z"
        fill="currentColor"
        stroke="none"
      />
      <path d="M0 -10 V-16" stroke-width="2.6" />
      <circle cx="0" cy="-18.5" r="2.6" fill="currentColor" stroke="none" />
      <circle cx="-20.5" cy="5" r="3" fill="currentColor" stroke="none" />
      <g fill="var(--mascot-detail)" stroke="none">
        <circle cx="-6.5" cy="2" r="3.4" />
        <circle cx="6.5" cy="2" r="3.4" />
      </g>
    </g>

    <!-- Tray: a serving cloche carrying code. -->
    <g transform="translate(33 22) rotate(-18)">
      <path d="M-13 3 a13 12 0 0 1 26 0 z" fill="currentColor" stroke="none" />
      <circle cx="0" cy="-10.5" r="2.2" fill="currentColor" stroke="none" />
      <path d="M-17 5.5 H17" stroke-width="3" />
      <path
        d="M-4.5 -5 l-3.2 2.6 l3.2 2.6 M4.5 -5 l3.2 2.6 l-3.2 2.6 M1.6 -6.4 l-3.2 7.6"
        stroke="var(--mascot-detail)"
        stroke-width="1.6"
      />
    </g>
  </svg>
</template>
