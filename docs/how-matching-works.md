# How matching works

GenericMatch compares the attributes printed in two catalogue records. The browser and CLI use the same Go engine.

1. **Select the brand.** Search tolerates typos so you can find the catalogue name. Confirm the name and strength from your pack before comparing. Search ranking does not decide the match.
2. **Read the formulation.** The engine parses each ingredient and its strength, the dosage form, and the release type. It applies verified name aliases and compatible mass unit conversions. Concentration units retain their amount-per-volume information.
3. **Compare exact keys.** Ingredient order is ignored. The normalized ingredients, strengths, dosage form, and release type must all agree. For example, a fictional 20 mg plain tablet differs from its 40 mg version and from its sustained-release version. Missing or ambiguous fields cause the engine to abstain.
4. **Compare equal quantities.** When both pack prices and comparable quantities are available, the engine compares the same number of tablets or capsules. Prescription estimates use the daily tablet count you enter and estimate a month as 30 days. Rows that cannot be compared are omitted from the savings total.

The catalogue is a dated snapshot. A match cannot establish clinical interchangeability, current availability, or the current price. Confirm with your doctor or pharmacist before switching. [Accuracy results](accuracy.md) · [Catalogue sources](data-sources.md)
