# Research

## Purpose

This project needs a real scientific validation lane, but that lane should not bloat the runtime.

The split is:

- `product lane`: the smallest practical self-hosted radio system
- `research lane`: scientific computing, validation, modeling, measurement, and experimentation

That means MATLAB, Julia, Python, DSPy, LangChain, LangSmith, and Common Lisp can all have a place here, but not as mandatory runtime dependencies for `stationd`.

## Core Rule

`stationd` must stay small.

Research tooling can be heavy. Production tooling should stay lean.

So the project is organized around two truths:

1. signal quality and protocol behavior should be scientifically validated
2. the runtime should still ship as a simple operational system

## What Must Be Verified

Before deeper runtime commitments, the project should verify:

- audio quality under multiple bitrate profiles
- low-bandwidth fallback behavior
- resampling and normalization behavior
- latency and jitter behavior under degraded conditions
- source adapter consistency across mic, line-in, and browser/app push
- join and reconnection behavior
- protocol compatibility across modern and constrained devices

## Tooling Roles

### Julia

Use Julia for:

- DSP prototyping
- reference filter chains
- resampling experiments
- signal analysis
- quality metrics
- offline conformance checks

Julia is a strong fit for mathematically serious DSP work without forcing that stack into the runtime.

### MATLAB

Use MATLAB for:

- trusted numerical cross-checking
- reference implementations
- signal processing verification
- lab-friendly comparison against Julia and runtime outputs

MATLAB belongs in the validation lane, not the station runtime.

### Python

Use Python for:

- experiment orchestration
- batch processing
- metrics pipelines
- dataset preparation
- result aggregation
- model-assisted research tooling

Python is also the natural place for:

- DSPy
- LangChain
- LangSmith

Those tools should be used only where they actually help:

- experiment management
- prompt-driven protocol analysis
- report generation
- evaluation pipelines

They should not become default dependencies of the actual radio runtime.

### Common Lisp

Use Common Lisp for:

- symbolic protocol reasoning
- language experiments
- formal or semi-formal rule modeling
- exploratory NLP and ontology work around the protocol

This is a research lane, not an operational requirement.

## Scientific Workflow

The intended workflow is:

1. define a signal-processing or protocol question
2. model it in Julia or MATLAB
3. orchestrate and measure it in Python
4. record results and reference fixtures
5. port validated behavior into the Go runtime only if it earns its place

This keeps the project honest.

## Repo Layout

- `research/julia/`
  Julia notebooks, scripts, packages, and DSP references

- `research/matlab/`
  MATLAB scripts, reference models, and comparison experiments

- `research/python/`
  experiment runners, analytics, evaluation harnesses, and AI-assisted research tooling

- `research/lisp/`
  symbolic models, protocol language experiments, and exploratory rule systems

- `research/assets/`
  golden audio samples, synthetic test inputs, expected outputs, and benchmark fixtures

## Validation Artifacts

The research lane should eventually produce:

- golden audio fixtures
- reference waveforms and spectra
- baseline latency and loss reports
- codec/profile comparison reports
- source-normalization reports
- compatibility matrices by device class
- clear pass/fail acceptance targets

## Product Boundary

What goes into `stationd`:

- only validated logic that is required for the product
- only dependencies justified by operational value
- only features that preserve simplicity

What stays outside:

- heavy experiment frameworks
- one-off numerical studies
- symbolic exploration that is not operationally required
- AI workflow tools that do not materially improve the station runtime

## Immediate Research Priorities

- validate the baseline high-quality profile
- define the low-bandwidth compatibility profile
- measure quality and latency trade-offs
- verify source normalization across input types
- define repeatable test fixtures
- produce reference outputs that the Go runtime can match

## Summary

We are not choosing between scientific rigor and practical engineering.

We are creating a system where:

- science validates the design
- Go ships the station
- TypeScript makes it reachable
- Zig can accelerate hot paths later
- research remains deep without making operations fragile
