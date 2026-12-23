-- Spiele aus mehreren Videos (Change spielwerk-analyse-teile): die Analyse
-- liegt am ersten Video (video_analyses), die übrigen Videos zeigen hierher.
-- Ein Video gehört zu höchstens einer Analyse (video_id ist der Schlüssel).
-- Die Zeilen leben nicht länger als die Analyse oder ihr Video.
CREATE TABLE video_analysis_parts (
    video_id          INTEGER PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    analysis_video_id INTEGER NOT NULL REFERENCES video_analyses(video_id) ON DELETE CASCADE,
    position          INTEGER NOT NULL
);
CREATE INDEX idx_video_analysis_parts_analysis ON video_analysis_parts(analysis_video_id);
