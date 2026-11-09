# Mass Unit

A unit of mass, such as the kilogram or the pound

**Natural Key**: Symbol

## Programmatic Information

- Mass Unit
    type: string
    desc: The symbol of the unit, e.g. "kg".
    validation:
        - must be one of the symbols or names below; symbols match exactly, names ignore case

Values:

| Name                | Symbol | System       | Kilograms                                |
| ------------------- | ------ | ------------ | ---------------------------------------- |
| Microgram           | µg     | Metric       | 0.000000001                              |
| Milligram           | mg     | Metric       | 0.000001                                 |
| Gram                | g      | Metric       | 0.001                                    |
| Kilogram            | kg     | Metric       | 1                                        |
| Quintal             | q      | Metric       | 100                                      |
| Tonne               | t      | Metric       | 1000                                     |
| Grain               | gr     | Avoirdupois  | 0.00006479891                            |
| Dram                | dr     | Avoirdupois  | 0.0017718451953125                       |
| Ounce               | oz     | Avoirdupois  | 0.028349523125                           |
| Pound               | lb     | Avoirdupois  | 0.45359237                               |
| Stone               | st     | Avoirdupois  | 6.35029318                               |
| Quarter             | qr     | Avoirdupois  | 12.70058636                              |
| Cental              | ctl    | Avoirdupois  | 45.359237                                |
| Hundredweight       | cwt    | Avoirdupois  | 50.80234544                              |
| Ton                 | ton    | Avoirdupois  | 1016.0469088                             |
| Pennyweight         | dwt    | Troy         | 0.00155517384                            |
| Scruple             | s.ap   | Apothecaries | 0.0012959782                             |
| Apothecaries Drachm | dr.ap  | Apothecaries | 0.0038879346                             |
| Apothecaries Ounce  | oz.ap  | Apothecaries | 0.0311034768                             |
| Slug                | slug   | Engineering  | 14.59390293720636482939632545931758530184 |

Operations:
    - Kilograms:
        inputs: (none)
        outputs:
            - number
        desc: Returns how many kilograms one of this unit is, from the Values table.

## Notes

- Serialize as the symbol (e.g. "kg"). Parsing accepts the symbol, matched exactly (so "mg" is a milligram, not a megagram), or the name in any letter case ("kilogram", "Apothecaries Ounce").
- There is no zero unit: an unset Mass Unit fails validation.
- Factors are exact by definition: the international pound is exactly 0.45359237 kg and the grain is exactly 64.79891 mg (1/7000 lb), and every avoirdupois, troy, and apothecaries unit is a whole number of pounds or grains. The slug is derived (one pound-force second squared per foot, using standard gravity 9.80665 m/s² and the foot 0.3048 m), so its factor is rounded.
- Avoirdupois units are the UK (imperial) ones: the hundredweight is the long hundredweight of 112 lb, and the ton is the long ton of 2240 lb. The US short hundredweight (100 lb) is the Cental, and the US short ton is not listed.
- The Dram is the avoirdupois dram (1/16 ounce); the Apothecaries Drachm is 3 scruples (60 grains). The Apothecaries Ounce is the same mass as the troy ounce (480 grains).
- The Tonne is also called the metric ton.
- The System column is for reference; it groups units but is not part of the model.
- https://www.legislation.gov.uk/uksi/1994/2867/schedule/made
- https://en.wikipedia.org/wiki/Avoirdupois, https://en.wikipedia.org/wiki/Troy_weight, https://en.wikipedia.org/wiki/Apothecaries%27_system
