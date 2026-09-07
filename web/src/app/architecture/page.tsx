"use client";

import { ArchitectureFlow } from "@/components/ArchitectureFlow";
import { MethodFooter, PageTitle } from "@/components/Shell";

export default function ArchitecturePage() {
  return (
    <>
      <PageTitle kicker="Design" title="How IAPI is put together" />
      <p className="mb-5 max-w-3xl text-sm leading-6 text-muted">
        Four layers, one contract. Python collects. Go compiles. The dashboard only reads published
        series and officer actions. Click a stage or play the path.
      </p>
      <ArchitectureFlow />
      <MethodFooter />
    </>
  );
}
