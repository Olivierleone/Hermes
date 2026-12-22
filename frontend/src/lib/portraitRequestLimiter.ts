import { RequestLimiter } from "./coverRequestLimiter";

export const MAX_CONCURRENT_PORTRAIT_REQUESTS = 3;
export const PORTRAIT_REQUEST_TIMEOUT = 15000;

export const portraitRequestLimiter = new RequestLimiter(
  MAX_CONCURRENT_PORTRAIT_REQUESTS
);