<template>
  <svg viewBox="0 0 680 410" aria-hidden="true" fill="none" xmlns="http://www.w3.org/2000/svg">
    <defs>
      <linearGradient id="fir" x2="0.8" y2="0.55"><stop stop-color="#419b74"/><stop offset=".55" stop-color="#18775a"/><stop offset="1" stop-color="#075240"/></linearGradient>
      <linearGradient id="hat" x2=".7" y2=".7"><stop stop-color="#ff935e"/><stop offset=".4" stop-color="#ef4637"/><stop offset="1" stop-color="#b42023"/></linearGradient>
      <radialGradient id="snow" cx=".37" cy=".24" r=".8"><stop stop-color="#fffef6"/><stop offset=".56" stop-color="#fdfaf0"/><stop offset=".91" stop-color="#cbe4dd"/><stop offset="1" stop-color="#b6d4d2"/></radialGradient>
      <radialGradient id="glow"><stop stop-color="#fff49a" stop-opacity=".8"/><stop offset=".4" stop-color="#ffcd52" stop-opacity=".2"/><stop offset="1" stop-color="#ffb344" stop-opacity="0"/></radialGradient>
      <linearGradient id="gold" x2=".5" y2="1"><stop stop-color="#fff6b1"/><stop offset=".4" stop-color="#ffdb62"/><stop offset="1" stop-color="#f59b24"/></linearGradient>
      <g id="tree">
        <path fill="currentColor" d="M0 0Q-14 35-31 48L-20 46Q-34 70-50 80L-34 78Q-45 97-67 111Q0 129 67 111Q45 97 34 78L50 80Q34 70 20 46L31 48Q14 35 0 0Z"/>
        <path fill="#e4f1e9" opacity=".77" d="M0 0L-30 48Q-6 42 1 30L24 40ZM-20 46l-30 34Q-24 76-14 60L-8 65ZM-34 78l-33 33 31-10 10-14Z"/>
      </g>
      <g id="bough">
        <path fill="url(#fir)" d="M0 0Q-36 74-129 137Q-143 148-108 151Q-68 162-29 156Q-13 169 28 158Q66 163 106 151Q139 152 128 137Q36 74 0 0"/>
        <path fill="#054638" opacity=".39" d="M-118 141Q-52 141-27 118L-44 143Q46 130 62 114L61 127L117 141Q36 167-5 154Q-41 164-118 141"/>
        <path fill="url(#snow)" d="M-128 137Q-83 105-56 74L-31 61Q-87 132-66 121L-87 136Q-95 142-104 139Q-133 150-128 137M52 78L76 101Q121 137 128 137Q142 156 109 142Q92 140 85 128L93 130Z"/>
      </g>
      <g id="bulb"><circle r="15" fill="url(#glow)"/><circle r="3.7" fill="#fff6b4"/></g>
      <g id="ornament"><path d="M0-10v-4" stroke="#d3a555" stroke-width="5"/><circle r="11.5" fill="currentColor"/><circle cx="-4" cy="-4" r="3" fill="white" opacity=".75"/><path d="M-6 7q10 5 15-7" stroke="#802f10" stroke-width="2" opacity=".22"/></g>
      <path id="spark" fill="#ffe9a4" d="M0-12Q2-1 10 0Q2 1 0 12Q-2 1-10 0Q-2-1 0-12"/>
      <g id="house">
        <path fill="#ac5436" d="M0 0v-52l38-32 36 32V0Z"/><path fill="#713c29" d="M74-52h50V0H74Z"/>
        <path fill="#9c482d" d="M40-82h51l42 34H74Z"/>
        <path fill="url(#snow)" d="M-8-54l39-35q6-5 14-4l50 2 41 34q7 15-10 11l-44-1q-8 1-15-5L39-75 0-43q-15 4-8-11"/>
        <g fill="#ffdd86" stroke="#69351f" stroke-width="3">
          <path d="M10-34h22v24H10ZM46-34h20v24H46ZM87-34h24v24H87Z"/><path d="M21-34v24m35-24v24m43-24v24M10-22h22m14 0h20m21 0h24"/>
        </g>
        <circle fill="url(#glow)" r="41" cx="25" cy="-22"/>
      </g>
    </defs>
    <g v-for="(star, i) in stars" :key="i">
      <use href="#spark" :transform="`translate(${star[0]} ${star[1]}) scale(${star[2]})`"/>
    </g>
    <circle cx="515" cy="92" r="123" fill="url(#glow)" opacity=".65"/>
    <circle cx="515" cy="92" r="56" fill="#fff5ce"/>
    <path d="M468 115q22 30 66 17t40-36q-8 53-61 52-35 0-45-33" fill="#ffe9ac"/>
    <g opacity=".9">
      <use v-for="i in 18" :key="i" href="#tree" :transform="`translate(${28+i*39} ${214-(i*93)%90}) scale(${.68+(i*31)%70/100} 1.45)`" :color="i%2 ? '#296e60' : '#185e50'"/>
    </g>
    <path d="M25 342Q162 272 306 293T570 257Q649 232 732 277V375H24Z" fill="#bddbd2"/>
    <use href="#house" transform="translate(525 275) scale(.83)"/>
    <use href="#house" transform="translate(120 308) scale(.56)"/>
    <use href="#tree" transform="translate(644 144) scale(.88 1.3)" color="#0b5345"/>
    <use href="#tree" transform="translate(102 180) scale(.8 1.3)" color="#125746"/>
    <path d="M-8 365Q145 287 322 307T553 282Q665 252 751 286V388H0" fill="#e1efe8"/>
    <ellipse cx="350" cy="356" rx="275" ry="28" fill="#a7cdc4" opacity=".65"/>
    <!-- Festooned tree -->
    <g transform="translate(303 45)">
      <path d="M-13 245h26v73h-26" fill="#75502d"/>
      <use href="#bough" transform="translate(0 101) scale(1.18)"/>
      <use href="#bough" transform="translate(0 57) scale(.98)"/>
      <use href="#bough" transform="translate(0 22) scale(.73 .78)"/>
      <use href="#bough" transform="scale(.5 .62)"/>
      <g v-for="(strand, n) in strands" :key="n">
        <path :d="strand.path" stroke="#c19449" stroke-width="1.6"/>
        <use v-for="(point, k) in strand.lights" :key="k" href="#bulb" :x="point[0]" :y="point[1]"/>
      </g>
      <use v-for="([x,y], i) in ornaments" :key="i" href="#ornament" :x="x" :y="y" :color="i%3 ? '#ed4234' : '#ffc33e'"/>
      <circle r="68" fill="url(#glow)"/>
      <path fill="url(#gold)" stroke="#ffe191" stroke-width="2" stroke-linejoin="round" d="M0-29L9-10 31-7 15 8 19 30 0 19-19 30-15 8-31-7-9-10Z"/>
      <path fill="#fff5b8" d="M0-27V2l-28-8 20-3ZM0 2l14 6 4 20Z"/>
    </g>
    <!-- Snowman and wool scarf -->
    <g transform="translate(475 260) rotate(5)">
      <g stroke="#774127" stroke-linecap="round" stroke-width="7">
        <path d="M-52 32l-73-45m20 11-2-23m-2 22-28 4M59 18l47-60m-13 19 27-7M98-30l-3-21"/>
      </g>
      <ellipse cy="26" rx="81" ry="77" fill="url(#snow)"/>
      <circle cy="22" r="6" fill="#362d2a"/><circle cy="49" r="6" fill="#362d2a"/>
      <path d="M24-25q52-3 50 54l-35 9Q48 5 16-8Z" fill="url(#hat)"/>
      <path d="M39 25l34-9M38 16l34-10" stroke="#ffcf7e" stroke-width="4"/>
      <ellipse cy="-64" rx="61" ry="56" fill="url(#snow)"/>
      <g fill="#372720"><ellipse cx="-30" cy="-70" rx="4.6" ry="6"/><ellipse cx="11" cy="-70" rx="4.6" ry="6"/></g>
      <g fill="#ff907e" opacity=".75"><ellipse cx="-42" cy="-54" rx="9" ry="6"/><ellipse cx="26" cy="-54" rx="10" ry="6"/></g>
      <path d="M-28-43q15 13 29-1" stroke="#4c2c24" stroke-width="3" stroke-linecap="round"/>
      <path d="M-36-54q-5-1 1-5l21-10q15-1 9 12-2 7-31 3" fill="#f68925"/>
      <path d="M-58-39Q-15-8 54-39q22 6 5 25Q-10 16-64-18q-8-14 6-21" fill="url(#hat)"/>
      <path d="M-40-26l-6 16m15-13-6 16m65-23 5 19m4-21 5 19" stroke="#ffd88b" stroke-width="4"/>
      <g transform="translate(0 -7) rotate(-15 0 -108)">
        <path d="M-56-96Q-33-171 18-163Q70-157 92-107L69-92 42-117 51-91Z" fill="url(#hat)"/>
        <path d="M30-150q15 18 14 46l21 5Z" fill="#ac2122"/>
        <path d="M-61-105q56-15 115-3 17 6 9 26-7 6-20 2-45-10-99 3-16 4-14-17 1-8 9-11" fill="url(#snow)"/>
        <circle cx="89" cy="-100" r="22" fill="url(#snow)"/>
      </g>
    </g>
    <g v-for="([x,y,s],i) in gifts" :key="i" :transform="`translate(${x} ${y}) scale(${s})`">
      <path d="M0 0v-66h81V0" :fill="i%2 ? '#f9b63e' : '#c53226'"/>
      <path d="M-4-68h90v19H-4Z" :fill="i%2 ? '#ffdb78' : '#f3543b'"/>
      <path d="M33 0v-67h14V0" :fill="i%2 ? '#c93225' : '#ffd26a'"/>
      <path d="M40-68C-4-72 30-109 40-68C87-78 52-107 40-68" :stroke="i%2 ? '#cf3c2c' : '#ffd460'" stroke-width="7"/>
    </g>
    <path d="M-80 395Q92 321 249 365Q354 399 482 361T764 307V426H-80Z" fill="#fcf9f0"/>
  </svg>
</template>

<script setup lang="ts">
const gifts = [[170,353,1.05],[242,365,.68],[319,365,.86],[573,347,.63]]
const stars = [[82,110,.7],[192,48,1.1],[387,39,.64],[400,121,1],[608,60,.92],[579,127,.5],[132,183,1],[49,222,.8],[669,106,.6]]
const ornaments = [[-21,82],[30,98],[6,145],[-63,133],[-39,186],[69,172],[37,206],[-88,237],[3,255],[97,251],[-19,39]]
const strands = Array.from({length:4}, (_,i) => {
  const w = 33+i*26
  const y = 50+55*i
  const dy = i%2 ? -16 : 16
  const lights = Array.from({length: 5+i*3},(_,k) => {
    const t = k/(4+i*3)
    return [w*(2*t-1),y+dy*(2*t-1)+90*t*(1-t)]
  })
  return { path: `M${-w} ${y-dy}Q0 ${y+45} ${w} ${y+dy}`, lights }
})
</script>
