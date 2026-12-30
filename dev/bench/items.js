export const make = () => Array.from({ length: 1000 }, (_, i) => ({ id: i + 1, label: "row " + i }));
export const bump = (rows) => rows.map((r, i) => (i % 10 ? r : { ...r, label: r.label + "!" }));
