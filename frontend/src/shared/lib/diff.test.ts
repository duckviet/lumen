import { diffLines } from "./diff";

const d = diffLines("a\nb\nc", "a\nx\nc\nd");
const got = d.map((l) => `${l.kind}:${l.text}`).join(",");
const want = "same:a,del:b,add:x,same:c,add:d";
if (got !== want) throw new Error(`diffLines: ${got} != ${want}`);
console.log("diff ok");
