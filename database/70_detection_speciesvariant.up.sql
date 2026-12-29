
UPDATE "species"
	SET "variant" = "ID"::TEXT
	WHERE "variant" = ''
	AND "name" IN (
		SELECT "name"
		FROM "species"
		GROUP BY "name"
		HAVING COUNT(*) > 1
	);

ALTER TABLE "species"
	ADD CONSTRAINT "UQ_species_name_variant" UNIQUE ("name", "variant");

ALTER TABLE "detection"
	ADD "speciesName" VARCHAR NOT NULL DEFAULT '';

ALTER TABLE "detection"
	ADD "speciesVariant" TEXT NOT NULL DEFAULT '';

ALTER TABLE "detection"
	ALTER COLUMN "speciesID" DROP NOT NULL;