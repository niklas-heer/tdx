## Why

A review before 1.0 found interactions that did something other than what the user asked for. `10j` moved one task, undo sometimes appeared dead, a filter could hide the selected task while keys still changed it, and `#größe` became the tag `gr`.

## What changes

- Counts accept zeros and stop at the end of the list.
- Edits that change nothing no longer take up undo steps.
- The cursor stays on a visible task when filters change, and on the same task when the file reloads. Keys always act on the task it marks: after a filtered search, after outdenting and after a reload they could act on another one.
- A reload while the section list is open no longer crashes.
- Other programs' frontmatter keys no longer switch off `read-only`. `manual-save` works there too. If tdx cannot read either value, it protects the file. A setting that changes on disk now applies when the file reloads.
- Restoring a version is one undo step.
- Tags accept letters of any script. A `#` inside a word, web address or code span no longer starts a tag. Tags, links and code are found by one reader that follows CommonMark.
- Indent and outdent work in manual-save mode like every other temporary edit.
- Search and command results with equal scores keep their order.
- Due dates are calendar dates, so clock changes cannot shift them.

## Impact

`list --tag` and the JSON `tags` field follow the new tag rule. A script that matched `gr` for `#größe`, or an address fragment such as `#part`, sees different tags. The Markdown files themselves are unchanged. The same review removed unreachable code, including a reader for a `config.yaml` that no command used and an older copy of the visible-task tree.
