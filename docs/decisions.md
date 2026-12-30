# Decisions

## 1. Collect first, then ask the model once

The other option is an agent loop, where the model picks each query. That can follow a trail across services. It is also slower, its cost varies, and a model that writes queries can overload Prometheus in the middle of an incident.

A fixed collection step gives the same load and nearly the same cost every time, and it can be tested. Its price is depth: pagewhy sees one pod only.

**Change it when** the scenarios show that wrong answers come from missing evidence and not from bad reasoning.

## 2. Rules and a model behind one interface

`Diagnoser` has two implementations. The rules are free, instant and predictable. They set the score that a model has to beat.

The rules fail in a useful way. They blame the probe in `07` and miss the bad setting in `08`, because they match words and cannot tell a symptom from a cause.

## 3. Secrets

There are two layers:

- Collectors name each field they copy. Environment variables are never read.
- Patterns remove passwords, tokens and keys from what is left.

Patterns alone are not enough. For sensitive logs, use the rules or a model that runs inside your own network.

## 4. The answer is checked in code

The prompt asks for citations. `Check` enforces them. It proves that the cited evidence exists. It does not prove that the evidence supports the cause, and the scenarios are what measure that.

## 5. Log lines are untrusted input

Anyone who can make an application log a line can put text in front of the model. Three things limit the damage:

- The model has no tools, so it cannot act.
- Evidence is encoded as JSON, so a line cannot close the block it sits in.
- The cause must come from a fixed list.

An attacker can still push the model toward a wrong cause. Scenario `10` tests for that.

## 6. "Wrong" and "missed" are counted apart

A wrong cause sends the on-call engineer in the wrong direction. "Unknown" only wastes the call. One accuracy number would hide the difference.

## 7. No client-go

pagewhy makes three GET requests to the Kubernetes API. The standard library covers that with a small amount of code and no dependencies. A controller that watches resources would need client-go.
