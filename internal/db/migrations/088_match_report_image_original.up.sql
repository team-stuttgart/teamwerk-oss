-- Originaldatei neben dem verkleinerten Bild: die Veröffentlichung nutzt das
-- verkleinerte, die Ablage unter Dokumente das Original. NULL = kein Original
-- hochgeladen (Altbestand, nicht lesbares Format).
ALTER TABLE match_report_images ADD COLUMN original_path TEXT;
