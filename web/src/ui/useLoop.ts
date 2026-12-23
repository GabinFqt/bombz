import { useEffect, useState } from 'preact/hooks'

/** Goes through steps in a loop, each with its own duration, and returns the current one. */
export function useLoop(durations: number[], playing = true) {
  const [step, setStep] = useState(0)
  const key = durations.join()
  useEffect(() => {
    if (!playing || durations.length === 0) return
    let at = 0
    let timer = setTimeout(next, durations[0])
    function next() {
      at = (at + 1) % durations.length
      setStep(at)
      timer = setTimeout(next, durations[at])
    }
    return () => {
      clearTimeout(timer)
      setStep(0)
    }
  }, [key, playing])
  return step
}
