# Drug identity resolution

The current catalog resolves only an exact normalized catalog slug. Live FDA requests use ingredient text in source-specific fields; the returned data does not establish an ingredient-to-product identity link. No aliases, combination-product exclusions, manufacturer mapping, NDC matching, or ambiguity review UI is implemented.

The planned identity layer links ingredient concepts to products through verified source identifiers (UNII, RxCUI, NDC, application number, SPL set ID) and records the matching method and source. Ambiguous candidates remain unresolved until human review.
