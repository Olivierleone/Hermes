export type CoverCandidate = {
  issueId: string;
  page: number;
  state: string;
  ambiguous?: boolean;
  reviewRequired?: boolean;
  evidence?: {kind?: string}[];
};

export function resolveCollectionCovers(
  rows: CoverCandidate[],
  pageCount: number,
) {
const byIssue = new Map<string,Set<number>>();
     const byPage = new Map<number,Set<string>>();
     const blocked = new Set<string>();
      const preferred = new Map<string,Set<number>>();
     const reviewLocations = new Map<string,Set<number>>();

     for (const row of rows) {
       if (typeof row.issueId !== "string" || !row.issueId ||
           !Number.isSafeInteger(row.page) ||
           row.page < 1 || row.page > pageCount) continue;

       if (["rejected","unmatched"].includes(row.state)) continue;

        if (!byPage.has(row.page)) byPage.set(row.page,new Set());
       byPage.get(row.page)!.add(row.issueId);

       const evidence = Array.isArray(row.evidence)
         ? row.evidence.map((e: {kind?: string}) => e.kind)
         : [];

       if (row.reviewRequired === true &&
           evidence.includes("ocr_issue_number") &&
           evidence.includes("omnibus_contents") &&
           evidence.includes("canonical_identity_metadata")) {
         if (!reviewLocations.has(row.issueId)) {
           reviewLocations.set(row.issueId,new Set());
         }
         reviewLocations.get(row.issueId)!.add(row.page);
       }

       if (row.reviewRequired === true &&
            row.state === "ambiguous" &&
            evidence.includes("numbered_sequence_preferred")) {
          if (!preferred.has(row.issueId)) {
            preferred.set(row.issueId,new Set());
          }
          preferred.get(row.issueId)!.add(row.page);
        }

        const reviewOnlyOCR =
         row.state === "ambiguous" &&
         row.reviewRequired === true &&
         evidence.includes("ocr_issue_number") &&
         evidence.includes("omnibus_contents") &&
         evidence.includes("canonical_identity_metadata") &&
         !evidence.includes("collection_duplicate_candidate");

       if ((row.ambiguous || row.state === "ambiguous") &&
           !reviewOnlyOCR) {
         blocked.add(row.issueId);
         continue;
       }

       if (!reviewOnlyOCR &&
           !["probable","verified"].includes(row.state)) continue;

       if (!byIssue.has(row.issueId)) byIssue.set(row.issueId,new Set());
       byIssue.get(row.issueId)!.add(row.page);
     }

     const pages: Record<string,number> = Object.create(null);

     for (const [id,candidates] of byIssue) {
       if (blocked.has(id) || candidates.size !== 1) continue;

       const page = Array.from(candidates)[0];

       if (byPage.get(page)?.size !== 1) continue;

       pages[id] = page;
     }

     for (const [id,candidates] of preferred) {
        if (candidates.size !== 1) continue;

        const page = Array.from(candidates)[0];

        if (byPage.get(page)?.size !== 1) continue;

        pages[id] = page;
      }

      const conflicts: Record<string,number[]> = Object.create(null);

     for (const [id,locations] of reviewLocations) {
       if (pages[id]) {
          conflicts[id] = Array.from(locations)
            .filter(page => page !== pages[id])
            .sort((a,b) => a-b);
          continue;
        }
       if (locations.size >= 1 ||
           Array.from(locations).some(page =>
             (byPage.get(page)?.size ?? 0) > 1
           )) {
         conflicts[id] = Array.from(locations).sort((a,b) => a-b);
       }
     }

     
return {pages,conflicts};
}
