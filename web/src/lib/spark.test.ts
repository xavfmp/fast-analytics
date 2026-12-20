import { describe, expect, it } from 'vitest';
import { sparkPath } from './spark';

describe('sparkPath', () => {
  it('is empty below two points', () => {
    expect(sparkPath([], 100, 20).line).toBe('');
    expect(sparkPath([1], 100, 20).line).toBe('');
  });
  it('maps min to the bottom and max to the top inside the padding', () => {
    const { line } = sparkPath([0, 10], 100, 20);
    expect(line.startsWith('M2,18')).toBe(true);
    expect(line.endsWith('98,2')).toBe(true);
  });
  it('draws a flat mid-height line when all values are equal, without NaN', () => {
    const { line, area } = sparkPath([0, 0, 0], 100, 20);
    expect(line).not.toContain('NaN');
    expect(area).not.toContain('NaN');
    expect(line).toBe('M2,10L50,10L98,10');
  });
  it('closes the area down to the baseline', () => {
    expect(sparkPath([1, 2], 100, 20).area.endsWith('Z')).toBe(true);
  });
});
