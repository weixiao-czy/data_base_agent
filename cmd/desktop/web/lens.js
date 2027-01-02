// The static spectrum is drawn once. Only the small optical viewport is shaded.
const tau = 2 * Math.PI
const vertex = `#version 300 es
out vec2 uv;
void main(){
  vec2 p=vec2((gl_VertexID<<1)&2,gl_VertexID&2);
  uv=vec2(p.x,1.-p.y);
  gl_Position=vec4(2.*p-1.,0.,1.);
}`
const fragment = `#version 300 es
precision highp float;
in vec2 uv;
out vec4 color;
uniform sampler2D scene;
uniform vec2 resolution,center;
uniform float phase,radius,night,stretch;

vec3 sampleAt(vec2 p) {
  p.y+=.06*sin(phase+p.x*10.)+.023*sin(phase*2.-p.x*16.);
  return texture(scene,vec2(p.x,.5+(p.y-.5)*.76)).rgb;
}
void main(){
  vec2 pos=uv*resolution;
  vec2 q=(pos-center)/radius;
  q*=vec2(1./stretch,stretch);
  float r=length(q);
  vec3 base=sampleAt(uv);
  float shade=length(q-vec2(0.,.15));
  base*=1.-.085*exp(-5.*max(0.,shade-.95));
  base+=vec3(.042,-.015,-.018)*exp(-1.55*shade*shade);
  if(r<1.02){
    // Spherical front surface, planar exit surface. Split the three
    // wavelengths by using slightly different indices of refraction.
    vec3 n=normalize(vec3(q*.965,sqrt(max(.001,1.-.93*r*r))));
    vec3 ray=vec3(0.,0.,-1.);
    vec2 thickness=radius*(.55+.58*n.z)/resolution;
    vec2 p=uv;
    vec3 glass=vec3(
      sampleAt(p+refract(ray,n,1./1.47).xy*thickness).r,
      sampleAt(p+refract(ray,n,1./1.50).xy*thickness).g,
      sampleAt(p+refract(ray,n,1./1.54).xy*thickness).b);
    vec3 ice=mix(vec3(1.,.945,.948),vec3(.26,.09,.12),night);
    glass=mix(glass,ice,.54*(1.-smoothstep(.6,1.,r)));
    float gloss=pow(max(0.,dot(n,normalize(vec3(-.5,-.74,.46)))),13.);
    float edge=pow(r,7.);
    float rim=exp(-pow(abs(r-.86)*11.,2.));
    glass=mix(glass,vec3(.84,.19,.23),(.24*rim+.55*edge)*(1.-.46*night));
    glass+=.72*gloss+.12*edge+.32*exp(-pow(abs(r-.945)*40.,2.));
    glass+=vec3(.30,.10,.12)*smoothstep(.64,.97,q.y);
    float aa=1.2/radius;
    base=mix(base,glass,1.-smoothstep(1.-aa,1.+aa,r));
  }
  color=vec4(base,1.);
}`

function spectrum(dark) {
  const source = document.createElement('canvas')
  source.width = 1600
  source.height = 380
  const c = source.getContext('2d')
  c.fillStyle = dark ? '#120e10' : '#fcfafa'
  c.fillRect(0, 0, 1600, 380)
  const swatch = c.createLinearGradient(0, 0, 1600, 0)
  for (const [position, rgb, alpha] of [
    [0, '235,96,92', 0],
    [0.21, '228,74,66', 0.48],
    [0.42, '204,37,43', 0.90],
    [0.61, '185,28,34', 0.84],
    [0.81, '225,82,98', 0.46],
    [1, '240,112,108', 0],
  ])
    swatch.addColorStop(position, `rgba(${rgb},${alpha})`)
  c.strokeStyle = swatch
  for (let i = 0; i < 44; i++) {
    const v = i / 43
    c.lineWidth = i % 5 === 0 ? 2 : 1.05
    c.globalAlpha = (i % 5 === 0 ? 0.7 : 0.34) * (dark ? 1 : 0.86)
    c.beginPath()
    c.moveTo(0, 180 + 68 * v)
    c.bezierCurveTo(390, 235 - 195 * v, 420, 74 + 240 * v, 800, 190)
    c.bezierCurveTo(1160, 340 - 275 * v, 1210, 24 + 198 * v, 1600, 202 - 48 * v)
    c.stroke()
  }
  return source
}

function optics(canvas) {
  const gl = canvas.getContext('webgl2', {
    alpha: false,
    antialias: false,
    depth: false,
    powerPreference: 'low-power',
  })
  if (!gl) return null
  const program = gl.createProgram()
  for (const [type, code] of [
    [gl.VERTEX_SHADER, vertex],
    [gl.FRAGMENT_SHADER, fragment],
  ]) {
    const shader = gl.createShader(type)
    gl.shaderSource(shader, code)
    gl.compileShader(shader)
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) return null
    gl.attachShader(program, shader)
    gl.deleteShader(shader)
  }
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return null
  gl.useProgram(program)
  const names = ['resolution', 'phase', 'radius', 'center', 'night', 'stretch']
  const loc = Object.fromEntries(names.map((k) => [k, gl.getUniformLocation(program, k)]))
  gl.bindTexture(gl.TEXTURE_2D, gl.createTexture())
  for (const attr of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T])
    gl.texParameteri(gl.TEXTURE_2D, attr, gl.CLAMP_TO_EDGE)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
  let uploaded
  return (source, x, y, r, t, dark, stretch) => {
    if (source !== uploaded) {
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, source)
      uploaded = source
    }
    gl.viewport(0, 0, canvas.width, canvas.height)
    gl.uniform2f(loc.resolution, canvas.width, canvas.height)
    gl.uniform2f(loc.center, x, y)
    gl.uniform1f(loc.radius, r)
    gl.uniform1f(loc.phase, t)
    gl.uniform1f(loc.night, Number(dark))
    gl.uniform1f(loc.stretch, stretch)
    gl.drawArrays(gl.TRIANGLES, 0, 3)
  }
}

const pages = [
  new Path2D('M16 54Q40 56 64 86Q84 58 112 54V88Q89 88 64 105Q39 88 16 88Z'),
  new Path2D('M30 34Q50 40 64 63V94Q49 79 30 76Z'),
  new Path2D('M98 34Q78 40 64 63V94Q79 79 98 76Z'),
  new Path2D('M64 13Q67 29 81 32Q67 35 64 51Q61 35 47 32Q61 29 64 13Z'),
]
function drawMark(c, x, y, r, t, dark) {
  c.save()
  c.translate(x, y)
  c.scale(r / 83, r / 83)
  c.translate(-64, -58)
  const ink = dark
    ? ['#f26d72', '#ffffff', '#ffdadb', '#ffffff']
    : ['#f28b8f', '#991b20', '#c4252b', '#b91c22']
  pages.forEach((p, i) => {
    c.fillStyle = ink[i]
    if (i === 3) c.translate(0, 2 * Math.sin(t))
    c.fill(p)
  })
  c.restore()
}

export function mountLens() {
  const host = document.getElementById('lens')
  const surface = host.firstElementChild
  const canvas = host.lastElementChild
  const c = canvas.getContext('2d')
  if (!c) return
  let shade = optics(surface)
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  let loop = 0,
    previous = 0,
    phase = 0,
    visible = false,
    source,
    dark
  let x = 0,
    y = 0,
    targetX = 0,
    targetY = 0,
    dragging = false
  let squash = 0
  let w, h, r
  function resize() {
    const dpr = Math.min(devicePixelRatio, 2)
    w = Math.round(host.clientWidth * dpr)
    h = Math.round(host.clientHeight * dpr)
    if (!w || !h) return
    r = h * 0.328
    for (const el of [surface, canvas]) {
      el.width = w
      el.height = h
    }
    wake()
  }
  function frame(now) {
    loop = 0
    const dt = Math.min(0.05, (now - previous) / 1000)
    previous = now
    if (!reduced.matches) {
      phase = (phase + (dt * tau) / 5) % tau
      const blend = 1 - Math.exp(-dt * (dragging ? 17 : 8))
      squash += (Math.min(0.09, Math.abs(targetX - x) * 0.18) - squash) * blend
      x += (targetX - x) * blend
      y += (targetY - y) * blend
    } else {
      x = y = phase = squash = 0
    }
    const night = document.documentElement.classList.contains('dark')
    if (night !== dark) {
      dark = night
      source = spectrum(dark)
    }
    const cx = w * (0.5 + x * 0.31) + r * 0.075 * Math.sin(phase)
    const cy = h * (0.5 + y * 0.085) + r * 0.045 * Math.cos(phase)
    c.clearRect(0, 0, w, h)
    if (shade) shade(source, cx, cy, r, phase, dark, 1 + squash)
    else {
      // Keep a usable mark on remote desktops without accelerated WebGL.
      c.drawImage(source, 0, -0.16 * h, w, 1.32 * h)
      c.save()
      c.beginPath()
      c.arc(cx, cy, r, 0, tau)
      c.clip()
      c.drawImage(source, -cx * 0.35, -cy * 0.35 - 0.16 * h, w * 1.35, h * 1.67)
      c.fillStyle = dark ? '#241215d9' : '#fff7f7d9'
      c.fill()
      c.strokeStyle = dark ? '#d9484e' : '#f4b8bc'
      c.lineWidth = r * 0.076
      c.stroke()
      c.restore()
    }
    drawMark(c, cx, cy, r, phase, dark)
    if (!reduced.matches) wake()
  }
  function wake() {
    if (
      loop ||
      !visible ||
      !w ||
      !h ||
      document.hidden ||
      !document.getElementById('workspace').hidden ||
      !document.getElementById('viewer').hidden ||
      document.querySelector('dialog').open
    )
      return
    loop = requestAnimationFrame(frame)
  }
  function sync() {
    cancelAnimationFrame(loop)
    loop = 0
    previous = performance.now()
    wake()
  }
  const observe = new MutationObserver(sync)
  for (const el of [
    document.documentElement,
    document.getElementById('workspace'),
    document.getElementById('viewer'),
    document.querySelector('dialog'),
  ])
    observe.observe(el, { attributes: true, attributeFilter: ['hidden', 'class', 'open'] })
  new ResizeObserver(resize).observe(host)
  new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting
    sync()
  }).observe(host)
  document.addEventListener('visibilitychange', sync)
  reduced.addEventListener('change', sync)
  surface.addEventListener('webglcontextlost', (e) => {
    e.preventDefault()
    shade = null
    sync()
  })
  surface.addEventListener('webglcontextrestored', () => {
    shade = optics(surface)
    sync()
  })
  function move(e) {
    const rect = host.getBoundingClientRect()
    const clamp = (v) => Math.max(-1, Math.min(1, v))
    targetX = clamp(((e.clientX - rect.left) / rect.width) * 2 - 1) * (dragging ? 1 : 0.28)
    targetY = clamp(((e.clientY - rect.top) / rect.height) * 2 - 1)
  }
  function release() {
    dragging = false
    targetX = targetY = 0
  }
  host.onpointerdown = (e) => {
    if (e.button !== 0 || reduced.matches) return
    host.setPointerCapture(e.pointerId)
    dragging = true
    move(e)
  }
  host.onpointermove = move
  host.onlostpointercapture = host.onpointercancel = host.onpointerup = release
  host.onpointerleave = () => {
    if (!dragging) release()
  }
}
