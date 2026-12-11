# FAERS methodology

The live view queries `patient.drug.medicinalproduct` for an exact quoted ingredient string and constrains `receivedate` to the selected rolling period. It requests the endpoint's frequency aggregation on `patient.reaction.reactionmeddrapt.exact`, capped at ten terms. This frequency query does not supply the total number of matching reports, so the report-count tile stays unavailable instead of treating reaction term counts as reports.

These are descriptive counts of submitted reports matching a product name string. They are not counts of exposed patients, adverse reaction rates, causal attributions, or comparisons between drugs. FAERS cases can contain multiple drugs and reactions, and follow-up versions can update prior cases. Case-version selection and deduplication are not applied, so the results are not suitable for operational trend interpretation.
