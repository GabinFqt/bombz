// Every sound is synthesized: nothing to download, and nothing runs in between.
import { signal } from '@preact/signals'

const MUTE_KEY = 'bombz.mute'
const REST_MS = 3000

export const muted = signal(localStorage.getItem(MUTE_KEY) === '1')

let audio: AudioContext | undefined
let rest = 0

// Browsers only allow sound after a first touch.
window.addEventListener('pointerdown', () => (audio ??= new AudioContext()), { once: true })

export function toggleSound() {
  muted.value = !muted.value
  localStorage.setItem(MUTE_KEY, muted.value ? '1' : '0')
  if (!muted.value) sound.solve()
}

function play(score: (ctx: AudioContext, at: number) => void) {
  if (muted.value || !audio || document.hidden) return
  const ctx = audio
  // The audio thread sleeps between sounds, to spare the battery.
  clearTimeout(rest)
  rest = window.setTimeout(() => ctx.suspend(), REST_MS)
  ctx.resume().then(() => score(ctx, ctx.currentTime + 0.01), () => {})
}

type Tone = { from: number; to?: number; at?: number; length: number; type?: OscillatorType; volume?: number }

function tone(ctx: AudioContext, start: number, { from, to = from, at = 0, length, type = 'square', volume = 0.12 }: Tone) {
  const osc = ctx.createOscillator()
  const gain = ctx.createGain()
  const t = start + at
  osc.type = type
  osc.frequency.setValueAtTime(from, t)
  osc.frequency.exponentialRampToValueAtTime(to, t + length)
  gain.gain.setValueAtTime(volume, t)
  gain.gain.exponentialRampToValueAtTime(0.0001, t + length)
  osc.connect(gain).connect(ctx.destination)
  osc.start(t)
  osc.stop(t + length)
}

function noise(ctx: AudioContext, start: number, length: number, cutoff: number, volume: number) {
  const buffer = ctx.createBuffer(1, ctx.sampleRate * length, ctx.sampleRate)
  const data = buffer.getChannelData(0)
  for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1
  const source = ctx.createBufferSource()
  const filter = ctx.createBiquadFilter()
  const gain = ctx.createGain()
  source.buffer = buffer
  filter.type = 'lowpass'
  filter.frequency.setValueAtTime(cutoff, start)
  filter.frequency.exponentialRampToValueAtTime(60, start + length)
  gain.gain.setValueAtTime(volume, start)
  gain.gain.exponentialRampToValueAtTime(0.0001, start + length)
  source.connect(filter).connect(gain).connect(ctx.destination)
  source.start(start)
}

const melody = (notes: number[], step: number, type: OscillatorType = 'square') =>
  play((ctx, t) => notes.forEach((from, i) => tone(ctx, t, { from, at: i * step, length: step * 1.6, type })))

export const sound = {
  /** One second of the countdown: more ticks as the end comes near. */
  tick(secondsLeft: number, rate: number) {
    const ticks = secondsLeft <= 10 ? 4 : secondsLeft <= 30 ? 2 : 1
    play((ctx, t) => {
      for (let i = 0; i < ticks; i++) {
        tone(ctx, t, { from: i % 2 ? 900 : 1200, at: i / ticks / rate, length: 0.035, volume: secondsLeft <= 30 ? 0.09 : 0.045 })
      }
    })
  },
  start: () => melody([262, 330, 392], 0.09),
  solve: () => melody([660, 880, 1320], 0.08, 'triangle'),
  strike: () => play((ctx, t) => [0, 0.17].forEach((at) => tone(ctx, t, { from: 150, to: 95, at, length: 0.15, type: 'sawtooth', volume: 0.22 }))),
  glitch: () => play((ctx, t) => [0, 0.12, 0.24].forEach((at) => tone(ctx, t, { from: 1400, to: 180, at, length: 0.1, type: 'sawtooth', volume: 0.1 }))),
  needy: () => play((ctx, t) => [0, 0.18, 0.36].forEach((at) => tone(ctx, t, { from: 520, to: 1040, at, length: 0.15, type: 'triangle', volume: 0.22 }))),
  steam: () => play((ctx, t) => noise(ctx, t, 0.25, 6000, 0.25)),
  win: () => melody([523, 523, 523, 659, 784, 659, 784, 1047], 0.13),
  boom: () =>
    play((ctx, t) => {
      noise(ctx, t, 1.8, 2400, 0.7)
      tone(ctx, t, { from: 130, to: 28, length: 1.2, type: 'sine', volume: 0.6 })
    }),
  ring: () => play((ctx, t) => [0, 0.08, 0.16, 0.24, 0.5, 0.58, 0.66, 0.74].forEach((at, i) => tone(ctx, t, { from: i % 2 ? 1180 : 940, at, length: 0.09, type: 'triangle', volume: 0.14 }))),
  beep: (ms: number) => play((ctx, t) => tone(ctx, t, { from: 620, length: ms / 1000, type: 'sine', volume: 0.2 })),
  /** One note for each disco color. */
  note: (n: number) => play((ctx, t) => tone(ctx, t, { from: [262, 330, 392, 523][n]!, length: 0.4, type: 'triangle', volume: 0.2 })),
}
