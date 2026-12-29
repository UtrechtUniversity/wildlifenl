ALTER TABLE "message"
	RENAME COLUMN "encounterMeters" TO "triggerMeters";
ALTER TABLE "message"
	RENAME COLUMN "encounterMinutes" TO "triggerMinutes";

ALTER TABLE "conveyance"
	ADD COLUMN "detectionID" UUID NULL;

ALTER TABLE "conveyance"
	ADD CONSTRAINT "FK__conveyance_detection"
	FOREIGN KEY ("detectionID") REFERENCES "detection"("ID")
	ON UPDATE RESTRICT ON DELETE RESTRICT;

ALTER TABLE "message"
    DROP CONSTRAINT "message_trigger_check";

ALTER TABLE "message"
    ADD CONSTRAINT "message_trigger_check"
    CHECK ("trigger" IN ('encounter', 'answer', 'alarm', 'detection'));