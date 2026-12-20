import type { Interval } from './format';

export interface Account { id: number; email: string; role: string; two_factor?: boolean }
export interface Site { id: number; owner_id?: number; domain: string; timezone: string; public_token?: string }
export interface Pt { t: Date; visitors: number; views: number }
export interface SummaryRes {
  visitors: number;
  views: number;
  timezone: string;
  series: { t: string; visitors: number; views: number }[];
  previous: { visitors: number; views: number };
}
export interface Row { value: string; label?: string; visitors: number; views: number }
export type PeriodKey = 'today' | '7d' | '30d' | '90d' | '12m' | '24m' | '36m' | '60m';
export interface Range { from: Date; to: Date; interval: Interval }
export interface City { country: string; city: string; lat: number; lon: number; visitors: number; views: number }
