## Why

A review before 1.0 found interactions that did something other than what the user asked for. `10j` moved one task, undo sometimes appeared dead, a filter could hide the selected task while keys still changed it, and `#größe` became the tag `gr`.

## What changes

- Counts accept zeros and stop at the end of the list.
- Undo skips snapshots that equal the current document.
- Choosing a filter moves the cursor to a visible task. An external reload keeps the cursor on the same task.
- Tags accept letters of any script. A `#` inside a word, web address or code span no longer starts a tag.
- Indent and outdent work in manual-save mode like every other temporary edit.
- Search and command results with equal scores keep their order.
- Days until a due date are correct across daylight-saving changes.

## Impact

`list --tag` and the JSON `tags` field follow the new tag rule. A script that matched `gr` for `#größe`, or an address fragment such as `#part`, sees different tags. The Markdown files themselves are unchanged. The same review removed unreachable code, including a reader for a `config.yaml` that no command used.
