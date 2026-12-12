# numcheck

Checks every number in an AI answer against the tool results the model was given.

Each number in the answer is marked:

- **found**: it matches a value in the tool results, allowing for the rounding the answer shows
- **near**: it is close to a value but doesn't match it
- **not found**: nothing in the tool results is close; the nearest value is reported

There is no AI judge: the same answer and tool results always give the same marks, and each mark says which value it came from.

Status: early work, not yet usable.

## Licence

MIT
