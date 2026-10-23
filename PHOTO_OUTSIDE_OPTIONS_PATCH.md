# Outside option photo captions — backend patch

Extract this archive into the backend root, overwriting the included files. Apply the matching frontend patch, then rebuild and deploy both applications. No files need deleting and no database migration is required. API paths remain unchanged.

The `options_external` slot permits at most two captions, matching the available camera and rain-sensor entries in the existing first-distributed-product summary. Camera precedes rain. A light sensor alone does not count as a rain sensor. Requests without explicit captions receive the same restricted server defaults. Explicit caption arrays must match the eligible field count; intentional blank strings retain their positions.

The server validates the outside-caption snapshot before processing and checks it again before committing the generated photo. The existing `option_signature` request field carries this snapshot. Responses expose an additive `outside_caption_signature` field on the option context.

New saved photos keep the caption identities in `settings.outside_caption_codes`, alongside their editable `settings.labels`, using the existing JSON settings column. Legacy unkeyed outside captions are flagged for review; their saved images are not deleted or rewritten automatically. Reprocessing saves the new restricted captions.

Files:

- `internal/models/vehicleGroupPhotoOptions.go`
- `internal/services/vehicleGroupPhotoOptions.go`
- `internal/services/vehicleGroupOutsidePhotoCaptions.go`
- `internal/services/vehicleGroupOutsidePhotoCaptions_test.go`
- `internal/services/vehicleGroupEquipmentPhoto.go`
- `internal/services/vehicleGroupVehiclePhoto.go`

The new regression tests cover field eligibility, caption order and count, blank edits, saved identities, stale snapshots, legacy review, and isolation from other photo slots. Focused Go checks passed using the actual service declarations and model/error definitions in an isolated standard-library test harness; formatting passed too. Full services/HTTP package tests require the project's external dependencies, which are unavailable in the verification environment.
