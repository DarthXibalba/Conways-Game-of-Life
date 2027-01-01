# Boolean logic gates

Run a preset from the repository root.

```sh
go run . grids/boolean-logic-gates/xor.json
```

Each preset runs its full truth table. In two-input grids, input A selects the row and input B selects the column. The NOT and buffer grids show input 0 on the left and input 1 on the right.

```text
             B=0    B=1
     A=0      00     01
     A=1      10     11
```

Read the center of each group of four diamond-shaped markers after seven generations. A 2×2 block means 1 and an empty center means 0. The results remain visible as the simulation runs.

To change an input, set its starting cell to 0 or 1 in the JSON. The input offsets below are `(x, y)` relative to the top-left cell of the output block. That cell is at zero-based coordinates `(10, 8)` in the upper-left case, `(32, 8)` in the upper-right, `(10, 28)` in the lower-left, and `(32, 28)` in the lower-right. The unary cases use the upper positions.

## Two-input truth tables

| Grid | Function | 00 | 01 | 10 | 11 | A offset | B offset |
| --- | --- | --- | --- | --- | --- | --- | --- |
| [AND](and.json) | A ∧ B | 0 | 0 | 0 | 1 | `(-1, -1)` | `(0, -1)` |
| [OR](or.json) | A ∨ B | 0 | 1 | 1 | 1 | `(-2, 3)` | `(-1, 4)` |
| [NAND](nand.json) | ¬(A ∧ B) | 1 | 1 | 1 | 0 | `(-1, -1)` | `(-1, 0)` |
| [NOR](nor.json) | ¬(A ∨ B) | 1 | 0 | 0 | 0 | `(0, 3)` | `(-1, -1)` |
| [XOR](xor.json) | A ⊕ B | 0 | 1 | 1 | 0 | `(2, 1)` | `(3, -1)` |
| [XNOR](xnor.json) | ¬(A ⊕ B) | 1 | 0 | 0 | 1 | `(-2, 1)` | `(2, 3)` |
| [Constant 0](constant_0.json) | 0 | 0 | 0 | 0 | 0 | `(0, -6)` | `(1, -6)` |
| [Constant 1](constant_1.json) | 1 | 1 | 1 | 1 | 1 | `(4, 4)` | `(-1, 4)` |
| [Pass A](pass_a.json) | A | 0 | 0 | 1 | 1 | `(-1, -1)` | `(3, -1)` |
| [Pass B](pass_b.json) | B | 0 | 1 | 0 | 1 | `(-2, -1)` | `(1, -1)` |
| [NOT A](not_a.json) | ¬A | 1 | 1 | 0 | 0 | `(-2, 0)` | `(-2, 4)` |
| [NOT B](not_b.json) | ¬B | 1 | 0 | 1 | 0 | `(-1, 3)` | `(-1, -1)` |
| [A implies B](a_implies_b.json) | A → B | 1 | 1 | 0 | 1 | `(-2, -3)` | `(-2, -4)` |
| [B implies A](b_implies_a.json) | B → A | 1 | 0 | 1 | 1 | `(-2, -4)` | `(-2, -3)` |
| [A AND NOT B](a_and_not_b.json) | A ∧ ¬B | 0 | 0 | 1 | 0 | `(-1, -1)` | `(3, 0)` |
| [B AND NOT A](b_and_not_a.json) | B ∧ ¬A | 0 | 1 | 0 | 0 | `(-1, -1)` | `(-1, 0)` |

## One-input truth tables

| Grid | Function | 0 | 1 | A offset |
| --- | --- | --- | --- | --- |
| [Buffer](buffer.json) | A | 0 | 1 | `(-1, -1)` |
| [NOT](not.json) | ¬A | 1 | 0 | `(-2, 0)` |
