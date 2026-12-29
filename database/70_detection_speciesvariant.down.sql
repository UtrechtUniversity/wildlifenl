ALTER TABLE "detection"
	DROP COLUMN "speciesVariant";

ALTER TABLE "detection"
	DROP COLUMN "speciesName";

DELETE FROM "conveyance"
	WHERE "alarmID" IN (
		SELECT "ID" FROM "alarm" WHERE "detectionID" IN (
			SELECT "ID" FROM "detection" WHERE "speciesID" IS NULL
		)
	);

DELETE FROM "alarm"
	WHERE "detectionID" IN (
		SELECT "ID" FROM "detection" WHERE "speciesID" IS NULL
	);

DELETE FROM "detectionAnimal"
	WHERE "detectionID" IN (
		SELECT "ID" FROM "detection" WHERE "speciesID" IS NULL
	);

DELETE FROM "detection"
	WHERE "speciesID" IS NULL;

ALTER TABLE "detection"
	ALTER COLUMN "speciesID" SET NOT NULL;

ALTER TABLE "species"
	DROP CONSTRAINT "UQ_species_name_variant";