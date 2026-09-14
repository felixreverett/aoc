import * as fs from "node:fs";
import { Signal, SignalPair, Signals, buildSignalPair } from "./signals";

/**
 * 1) split(\n\n)
 * 2) subsplit by \n
 * 3) process each item into a custom recursive type?
 * 4) use pattern matching
*/

function partOne(path: string) {
  const fileContents: string[][] = fs
    .readFileSync(path, "utf-8")
    .replaceAll("\r", "")
    .split("\n\n")
    .map(i => i.split("\n"));

  console.log(fileContents);

  //const signalPairs: Signals = fileContents
  //  .map(i => buildSignalPair(i))
}

partOne("13/sample-input.txt");