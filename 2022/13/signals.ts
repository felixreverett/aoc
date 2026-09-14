/// Helper file for day 13

export type Signal =
  | { kind: "integer"; value: number }
  | { kind: "signal"; value: Signal[] }

export type SignalPair = [Signal, Signal]

export type Signals = { index: number; value: SignalPair }

/** Takes a (string, string) tuple (in array form) and returns a SignalPair */
export function buildSignalPair(input: string[]) {
  
}

function parseSignal(tokens: string) {
  
}