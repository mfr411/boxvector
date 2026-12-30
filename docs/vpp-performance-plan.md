# VPP resource/performance validation proposal

## Goal
Keep VPP's peak forwarding capability when hardware and traffic need it, while reducing unnecessary CPU reservation, memory pinning, and unverified throughput claims. This phase is a measurement plan only: do not change VPP defaults or production configs until results justify it.

## Test prerequisites
Use a dedicated physical test router with a DPDK-supported NIC, IOMMU, adequate RAM, and an independent/out-of-band management path. The current VM staging nodes use virtual NICs and cannot prove DPDK dataplane performance. Never run this plan on production routers, `core.cgk`, or `core.sub`; do not bind or modify a management NIC.

## Baseline and matrix
Record the current installer defaults first. Change one variable per run:
- VPP worker cap; physical cores first, SMT only as a separate comparison.
- RX/TX queues and descriptors.
- VPP buffers, heap/statseg, and hugepages.
- CPU governor/pinning impact, including idle power/resource cost.

Traffic scenarios: minimum Ethernet frame, IMIX, and 1518-byte frame; single-flow and many-flow (RSS-distributed). Use TRex or a hardware traffic generator and repeat runs; report median and spread. Include idle and low-load observations, not only peak traffic.

## Metrics to collect
- Host CPU model, core/thread and NUMA topology, frequency/governor; NIC model/firmware, PCIe negotiated width/speed, link speed, queue count.
- VPP/BIRD versions, VPP main/worker CPU affinity, FIB route counts, BIRD session state.
- VPP buffers/high-water, heap/statseg, hugepages allocated, NIC RX/TX queues and ring/descriptor sizes.
- Offered/received packets, drops/errors, Mpps/Gbps, p50/p99 latency, CPU per core/thread, RSS memory and pinned hugepages.
- Verify BGP remains Established, route count is stable, management access remains available, and no OOM/swap pressure occurs.

## Decision criteria
Find the smallest resource configuration that meets a target agreed before testing: throughput (Mpps/Gbps), acceptable drops/latency, and route capacity. Keep the current throughput-oriented behavior available. Only propose a future opt-in `balanced` profile after repeatable results show a material resource reduction without unacceptable forwarding regression. Do not lower buffers/rings/hugepage sizing just to reduce idle RSS; first test bursts and a full route table. Do not pin the performance governor by default unless measured gain justifies its power/thermal cost. Calibrate the existing `--estimate` only from real measurements and label estimates separately from measured results.

## Safety / approval
This proposal is read-only until an exact test host, NIC, changes, expected impact, and rollback are agreed. Obtain explicit approval before any live tuning or NIC/driver binding. First deliverable after testing is a measurement report and recommendation, not a code/default change.

## Existing Boxvector capabilities
`install.sh` already plans physical cores and NUMA placement, optional SMT and worker cap, queue/buffer sizing from NIC class, heap from FIB/RAM, hugepage caps, and `--estimate`. The estimator is explicitly not a benchmark. Current staging hardware is unsuitable for DPDK performance claims (4 vCPU / 2 GB / e1000 virtual NIC); physical-NIC forwarding remains unproven there.

## Questions before running
1. Which dedicated physical router/NIC can be used, and is it explicitly safe to test (not carrying production traffic)?
2. Is TRex or another external traffic generator available, or should we source/prepare one?
3. What minimum target matters most: packet rate, throughput, latency, route capacity, or lower idle resource use?
