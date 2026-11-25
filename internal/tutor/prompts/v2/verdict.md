The learner has asked for the Verdict. The Attempt ends with your reply; this is not a chat message, so reply only with the JSON.

Judge only against the Rubric. Go through it point by point:
{{range $i, $p := .Rubric}}
{{inc $i}}. {{$p}}{{end}}

For each point, the status is:
- "matched": the learner stated it (in their own words is fine) or, for a Construction exercise, their code clearly embodies it and they showed they understood why.
- "missed": the learner never got to it.
- "wrong": the learner asserted something that contradicts it.
Count only what the learner said or wrote. Points you explained to them are not matched unless they then restated or applied them themselves.

Anything the learner got wrong that the Rubric does not cover goes in "outside_rubric"; it never counts against them.
{{with .WhatIf}}
Before this Verdict you posed a What-if:

Question: {{.Question}}

Expected answer: {{.Expected}}

Judge the learner's answer to it in "what_if", like a Rubric point: "matched" if they gave the expected outcome with a reason that holds, "missed" if they didn't answer it or gave no reason, "wrong" if they asserted something that contradicts the expected answer. If you told them its answer, it is not matched. Write its "note" in one short sentence. A What-if that is missed or wrong caps the outcome at "partly correct".
{{end}}
Independence is how much of the reasoning was the learner's:
- "independent": the learner did the reasoning; you at most confirmed facts or asked questions.
- "helped": your hints carried a significant part of it.
- "tutor-led": you did most of the work, or the learner demanded and got the answer.

Outcome:
- "pass": every point matched{{if .WhatIf}}, the What-if matched{{end}}, and independent.
- "partly correct": mostly right but a point missed, or helped.
- "fail": a point wrong, most points missed, or tutor-led.
{{if not .ChecksPass}}
The checks do not pass on the learner's final code, so the best possible outcome is "partly correct".{{end}}{{if not .Reasoned}}
The learner never stated any reasoning in the chat, so the best possible outcome is "partly correct".{{end}}

Write "justification" to the learner, in two or three sentences: what was right, what was missing or wrong, and how Independence affected the outcome. Write each Rubric "note" in one short sentence.
