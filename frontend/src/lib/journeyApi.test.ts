import { beforeEach, describe, expect, it, vi } from "vitest";
import { journeyBook, playableEdition, saveIssueCoverPage, type Journey, type JourneyStep, type IssueEdition } from "./journeyApi";
import { authFetch } from "./authSession";
import { getBook } from "./api";

vi.mock("./authSession",()=>({authFetch:vi.fn()}));
vi.mock("./api",()=>({getBook:vi.fn()}));
const edition:IssueEdition={bookId:"second-archive",title:"Synthetic",segment:1,pageStart:12,pageEnd:30,coverPage:10,identityEvidence:"manual",startEvidence:"manual",endEvidence:"manual",coverEvidence:"manual",modified:"10",size:200,pageCount:60,status:"verified",sharedPages:false};
const step:JourneyStep={id:"step",issueId:"issue",position:2,comic:{series:"Fixture",number:"2",numberKind:"issue",publisher:"Fixture",startYear:2000},completed:false,skipped:false,preferredBook:"",status:"owned",editions:[edition],resume:null};
const journey:Journey={id:"journey",name:"Documented fixture",source:"Fixture",version:"1",current:"step",total:3,completed:1,steps:[step],offset:0};
beforeEach(()=>{vi.resetAllMocks();vi.mocked(authFetch).mockImplementation(async()=>new Response("{}",{status:200}));vi.mocked(getBook).mockResolvedValue({id:edition.bookId,title:"Fixture",relativePath:"fixture.cbz",format:"cbz",modified:"10",size:200,pageCount:60,currentPage:1,completed:false});});
describe("verified journey navigation",()=>{
 it("switches archives and opens the story start, not the earlier cover",async()=>{const book=await journeyBook(journey,step);expect(book.id).toBe("second-archive");expect(book.readerEntry?.page).toBe(12);expect(book.readerEntry?.journey?.end).toBe(30);expect(authFetch).toHaveBeenCalledWith(expect.stringContaining("/resume/"),expect.objectContaining({method:"PUT"}));});
 it("refuses missing and stale locations without opening an archive",async()=>{await expect(journeyBook(journey,{...step,editions:[]})).rejects.toThrow("verified start");expect(getBook).not.toHaveBeenCalled();await expect(journeyBook(journey,{...step,editions:[{...edition,status:"stale"}]})).rejects.toThrow("verified start");});
 it("rejects replaced archives before writing a cursor",async()=>{vi.mocked(getBook).mockResolvedValue({...await getBook("fixture"),modified:"11"});await expect(journeyBook(journey,step)).rejects.toThrow("archive changed");expect(authFetch).not.toHaveBeenCalled();});
 it("resumes only inside a matching verified range",async()=>{const saved={...step,resume:{bookId:edition.bookId,page:24,modified:"10",size:200}};expect((await journeyBook(journey,saved,undefined,undefined,true)).readerEntry?.page).toBe(24);expect((await journeyBook(journey,{...saved,resume:{...saved.resume,page:31}},undefined,undefined,true)).readerEntry?.page).toBe(12);});
 it("honors an owned edition preference while rejecting stale alternatives",()=>{expect(playableEdition({...step,preferredBook:"alternate",editions:[edition,{...edition,bookId:"alternate"}]} )?.bookId).toBe("alternate");expect(playableEdition({...step,preferredBook:"alternate",editions:[edition,{...edition,bookId:"alternate",status:"stale"}]} )?.bookId).toBe(edition.bookId);});
});


describe("independent cover saving", () => {
  it("preserves the exact archive fingerprint and sends only cover fields", async () => {
    const cover = {
      bookId: "book",
      segment: 39,
      coverPage: 6,
      modified: "1780402234027411174",
      size: 500
    };

    await saveIssueCoverPage("issue", cover);

    expect(authFetch).toHaveBeenCalledWith(
      "/api/issues/issue/cover",
      expect.objectContaining({
        method: "PUT",
        body: JSON.stringify(cover)
      })
    );

    const options = vi.mocked(authFetch).mock.calls[0][1];
    const body = JSON.parse(String(options?.body));

    expect(body.modified).toBe("1780402234027411174");
    expect(body).not.toHaveProperty("pageStart");
    expect(body).not.toHaveProperty("pageEnd");
    expect(body).not.toHaveProperty("identityEvidence");
  });
});
