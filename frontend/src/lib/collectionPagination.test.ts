import { describe, expect, it } from "vitest";
import {
  parseCollectionTotal,
  collectionHasNext,
  clampCollectionOffset,
  collectionVisiblePages,
} from "./collectionPagination";

describe("collection pagination metadata", () => {
  it.each([
    ["120",0,48,120],
    ["120",48,48,120],
    ["120",96,24,120],
    ["120",120,0,120],
    ["96",48,48,96],
    ["0",0,0,0],
    ["2000",1968,32,2000],
    [null,0,48,null],
    ["",0,48,null],
    ["abc",0,48,null],
    ["-1",0,0,null],
    ["48.5",0,48,null],
    ["2001",0,48,null],
    ["999999999999999999",0,48,null],
    ["120",96,48,null],
    ["0",0,1,null],
    ["48",-1,48,null],
    ["48",0,49,null],
  ])("validates %s at offset %s with count %s",
    (header,offset,count,expected) => {
      expect(parseCollectionTotal(
        header,offset,count,
      )).toBe(expected);
    },
  );
});

describe("collection next page", () => {
  it.each([
    [96,0,48,true],
    [96,48,48,false],
    [120,48,48,true],
    [120,96,24,false],
    [0,0,0,false],
    [null,0,48,true],
    [null,48,24,false],
    [null,96,0,false],
  ])("handles total %s at offset %s",
    (total,offset,count,expected) => {
      expect(collectionHasNext(
        total,offset,count,
      )).toBe(expected);
    },
  );
});

describe("collection offset recovery", () => {
  it.each([
    [0,120,0],
    [48,120,48],
    [120,120,96],
    [144,96,48],
    [96,0,0],
    [10000,1,0],
    [10000,2000,1968],
    [-48,120,0],
  ])("clamps offset %s for total %s",
    (offset,total,expected) => {
      expect(clampCollectionOffset(
        offset,total,
      )).toBe(expected);
    },
  );
});

describe("collection visible page buttons", () => {
  it.each([
    [null,1,[]],
    [0,1,[]],
    [1,1,[1]],
    [3,2,[1,2,3]],
    [10,1,[1,2,3,10]],
    [10,5,[1,3,4,5,6,7,10]],
    [10,10,[1,8,9,10]],
    [42,21,[1,19,20,21,22,23,42]],
    [43,1,[]],
    [1000000000,1,[]],
  ])("renders bounded controls for %s pages",
    (total,current,expected) => {
      expect(collectionVisiblePages(
        total,current,
      )).toEqual(expected);
    },
  );
});