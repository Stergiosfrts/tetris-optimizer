package main

func ShiftToZero(t Tetromino) Tetromino {
	Xmin := t.Points[0].X
	Ymin := t.Points[0].Y
	for _, point := range t.Points {
		if point.X < Xmin {
			Xmin = point.X
		}
		if point.Y < Ymin {
			Ymin = point.Y
		}
	}
	for i := 0; i < 4; i++ {
		t.Points[i].X = t.Points[i].X - Xmin
		t.Points[i].Y = t.Points[i].Y - Ymin
	}
	return t
}
