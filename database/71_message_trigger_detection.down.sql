ALTER TABLE "message"
	RENAME COLUMN "triggerMeters" TO "encounterMeters";
ALTER TABLE "message"
	RENAME COLUMN "triggerMinutes" TO "encounterMinutes";

ALTER TABLE "conveyance"
	DROP COLUMN "detectionID";

ALTER TABLE "message"
    DROP CONSTRAINT "message_trigger_check";

ALTER TABLE "message"
    ADD CONSTRAINT "message_trigger_check"
    CHECK ("trigger" IN ('encounter', 'answer', 'alarm'));
