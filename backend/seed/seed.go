package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/medislot-clinic/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ptrTime(t time.Time) *time.Time { return &t }

func defaultVariants(basePrice float64, cap int) []models.Variant {
	second := basePrice + 15
	if basePrice == 0 {
		second = 0
	}
	return []models.Variant{
		{ID: "std", Label: "Standard", Price: basePrice, Stock: cap},
		{ID: "pro", Label: "Plus / Priority", Price: second, Stock: cap},
	}
}

func defaultLessons(title string) []models.Lesson {
	return []models.Lesson{
		{ID: "l1", Title: "1. Introduction to " + title, Duration: "12 min", Summary: "Core concepts, setup, and real-world walkthrough."},
		{ID: "l2", Title: "2. Applied Lab & Edge Cases", Duration: "18 min", Summary: "Hands-on debugging, state transitions, and verification."},
		{ID: "l3", Title: "3. Production Checklist", Duration: "15 min", Summary: "Validation, caching, and final review."},
	}
}

func defaultQuiz(title string) []models.QuizQuestion {
	return []models.QuizQuestion{
		{Prompt: "Which HTTP status code indicates a malformed resource ID in " + title + "?", Options: []string{"200 OK", "400 Bad Request", "404 Not Found", "500 Internal Server Error"}, CorrectOption: 1},
		{Prompt: "What should happen when Redis is temporarily unavailable?", Options: []string{"Panic immediately", "Degrade gracefully to MongoDB", "Return empty JSON forever", "Disable authentication"}, CorrectOption: 1},
		{Prompt: "Where should server-side pricing and ownership checks run?", Options: []string{"Browser localStorage", "CSS styles", "Backend API handlers", "Client query params"}, CorrectOption: 2},
	}
}

func EnsureSeeded(ctx context.Context, db *mongo.Database) error {
	count, err := db.Collection("items").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[Seed] Empty database detected — seeding competition fixtures...")
	return SeedAll(ctx, db, false)
}

func SeedAll(ctx context.Context, db *mongo.Database, reset bool) error {
	if reset {
		for _, col := range []string{"users", "items", "records", "audit_logs"} {
			_ = db.Collection(col).Drop(ctx)
		}
	}

	now := time.Now().UTC()
	userHash, _ := bcrypt.GenerateFromPassword([]byte("DemoUser@123"), 10)
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("DemoAdmin@123"), 10)
	superHash, _ := bcrypt.GenerateFromPassword([]byte("SuperAdmin@123"), 10)

	users := []models.User{
		{UserCode: "PAT001", Name: "Demo Patient", Email: "user@demo.local", Password: string(userHash), Role: "patient", CreatedAt: now},
		{UserCode: "PAT002", Name: "Alice Sharma", Email: "alice@demo.local", Password: string(userHash), Role: "patient", CreatedAt: now},
		{UserCode: "ADM001", Name: "Operations Admin", Email: "admin@demo.local", Password: string(adminHash), Role: "admin", CreatedAt: now},
		{UserCode: "SUP001", Name: "Super Admin", Email: "superadmin@demo.local", Password: string(superHash), Role: "super_admin", CreatedAt: now},
	}
	for _, u := range users {
		_, _ = db.Collection("users").UpdateOne(
			ctx,
			bson.M{"email": u.Email},
			bson.M{"$setOnInsert": u},
			options.Update().SetUpsert(true),
		)
	}

	items := []models.PrimaryItem{
		{Slug: "clinic-01", Title: "Dr. Aarav Mehta — Heart Screening", Subtitle: "Cardiology Series", Description: "Preventive ECG & lipid consultation session", Category: "Cardiology", Price: 85.00, Capacity: 20, Rating: 4.9, RatingCount: 11, ImageURL: "/samples/item-01.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Aarav Mehta", ScheduleDate: "2027-02-06", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(85.00, 20), CreatedAt: now.Add(-time.Duration(1) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-02", Title: "Dr. Kavya Nair — Hypertension Clinic", Subtitle: "Cardiology Series", Description: "Blood pressure management and Holter review", Category: "Cardiology", Price: 75.00, Capacity: 16, Rating: 4.8, RatingCount: 12, ImageURL: "/samples/item-02.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kavya Nair", ScheduleDate: "2027-02-07", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(75.00, 16), CreatedAt: now.Add(-time.Duration(2) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-03", Title: "Cardiac Rehab Workshop", Subtitle: "Cardiology Series", Description: "Guided post-recovery exercise & nutrition camp", Category: "Cardiology", Price: 45.00, Capacity: 30, Rating: 4.8, RatingCount: 13, ImageURL: "/samples/item-03.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Vikram Rao", ScheduleDate: "2027-02-08", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(45.00, 30), CreatedAt: now.Add(-time.Duration(3) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-04", Title: "Dr. Vikram Rao — Arrhythmia Eval", Subtitle: "Cardiology Series", Description: "Specialist rhythm & echo consultation", Category: "Cardiology", Price: 110.00, Capacity: 12, Rating: 4.7, RatingCount: 14, ImageURL: "/samples/item-04.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Sneha Iyer", ScheduleDate: "2027-02-09", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(110.00, 12), CreatedAt: now.Add(-time.Duration(4) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-05", Title: "Senior Heart Checkup Camp", Subtitle: "Cardiology Series", Description: "Comprehensive cardiac panel & physician consult", Category: "Cardiology", Price: 60.00, Capacity: 25, Rating: 4.6, RatingCount: 15, ImageURL: "/samples/item-05.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Ananya Das", ScheduleDate: "2027-02-10", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(60.00, 25), CreatedAt: now.Add(-time.Duration(5) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-06", Title: "Tele-Cardiology Follow-up", Subtitle: "Cardiology Series", Description: "15-minute video prescription & report review", Category: "Cardiology", Price: 35.00, Capacity: 40, Rating: 4.5, RatingCount: 16, ImageURL: "/samples/item-06.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kabir Joshi", ScheduleDate: "2027-02-11", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(35.00, 40), CreatedAt: now.Add(-time.Duration(6) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-07", Title: "Dr. Sneha Iyer — Skin & Allergy Clinic", Subtitle: "Dermatology Series", Description: "Patch testing and eczema treatment plan", Category: "Dermatology", Price: 65.00, Capacity: 18, Rating: 4.8, RatingCount: 17, ImageURL: "/samples/item-07.svg", Status: "active", Location: "Dermatology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Aarav Mehta", ScheduleDate: "2027-02-12", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(65.00, 18), CreatedAt: now.Add(-time.Duration(7) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-08", Title: "Dr. Rohan Verma — Acne & Laser Care", Subtitle: "Dermatology Series", Description: "Dermatology consult with personalized regimen", Category: "Dermatology", Price: 70.00, Capacity: 14, Rating: 4.7, RatingCount: 18, ImageURL: "/samples/item-08.svg", Status: "active", Location: "Dermatology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kavya Nair", ScheduleDate: "2027-02-13", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(70.00, 14), CreatedAt: now.Add(-time.Duration(8) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-09", Title: "Pediatric Skin Wellness Camp", Subtitle: "Dermatology Series", Description: "Gentle rash and atopic care session", Category: "Dermatology", Price: 50.00, Capacity: 22, Rating: 4.6, RatingCount: 19, ImageURL: "/samples/item-09.svg", Status: "active", Location: "Dermatology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Vikram Rao", ScheduleDate: "2027-02-14", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(50.00, 22), CreatedAt: now.Add(-time.Duration(9) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-10", Title: "Mole Mapping & Dermoscopy", Subtitle: "Dermatology Series", Description: "Full-body preventive skin screening", Category: "Dermatology", Price: 90.00, Capacity: 10, Rating: 4.9, RatingCount: 20, ImageURL: "/samples/item-10.svg", Status: "active", Location: "Dermatology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Sneha Iyer", ScheduleDate: "2027-02-15", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(90.00, 10), CreatedAt: now.Add(-time.Duration(10) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-11", Title: "Hair & Scalp Diagnostic", Subtitle: "Dermatology Series", Description: "Trichoscopy and nutritional blood-work plan", Category: "Dermatology", Price: 60.00, Capacity: 15, Rating: 4.5, RatingCount: 21, ImageURL: "/samples/item-11.svg", Status: "active", Location: "Dermatology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Ananya Das", ScheduleDate: "2027-02-16", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(60.00, 15), CreatedAt: now.Add(-time.Duration(11) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-12", Title: "Express Telederm Review", Subtitle: "Dermatology Series", Description: "Photo-assisted dermatology consultation", Category: "Dermatology", Price: 30.00, Capacity: 35, Rating: 4.4, RatingCount: 22, ImageURL: "/samples/item-12.svg", Status: "active", Location: "Dermatology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kabir Joshi", ScheduleDate: "2027-02-17", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(30.00, 35), CreatedAt: now.Add(-time.Duration(12) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-13", Title: "Dr. Ananya Das — Child Immunization", Subtitle: "Pediatrics Series", Description: "Scheduled pediatric vaccine & growth check", Category: "Pediatrics", Price: 40.00, Capacity: 24, Rating: 4.9, RatingCount: 23, ImageURL: "/samples/item-13.svg", Status: "active", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Aarav Mehta", ScheduleDate: "2027-02-18", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(40.00, 24), CreatedAt: now.Add(-time.Duration(13) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-14", Title: "Well-Baby Milestone Check", Subtitle: "Pediatrics Series", Description: "Infant nutrition and developmental screening", Category: "Pediatrics", Price: 45.00, Capacity: 18, Rating: 4.8, RatingCount: 24, ImageURL: "/samples/item-14.svg", Status: "active", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kavya Nair", ScheduleDate: "2027-02-19", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(45.00, 18), CreatedAt: now.Add(-time.Duration(14) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-15", Title: "Pediatric Asthma & Allergy", Subtitle: "Pediatrics Series", Description: "Spirometry and inhaler action plan workshop", Category: "Pediatrics", Price: 55.00, Capacity: 16, Rating: 4.7, RatingCount: 25, ImageURL: "/samples/item-15.svg", Status: "active", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Vikram Rao", ScheduleDate: "2027-02-20", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(55.00, 16), CreatedAt: now.Add(-time.Duration(15) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-16", Title: "School Readiness Health Camp", Subtitle: "Pediatrics Series", Description: "Vision, dental & general pediatric fitness", Category: "Pediatrics", Price: 35.00, Capacity: 30, Rating: 4.6, RatingCount: 26, ImageURL: "/samples/item-16.svg", Status: "active", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Sneha Iyer", ScheduleDate: "2027-02-21", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(35.00, 30), CreatedAt: now.Add(-time.Duration(16) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-17", Title: "Adolescent Nutrition Clinic", Subtitle: "Pediatrics Series", Description: "Growth chart & teen wellness counseling", Category: "Pediatrics", Price: 48.00, Capacity: 20, Rating: 4.5, RatingCount: 27, ImageURL: "/samples/item-17.svg", Status: "active", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Ananya Das", ScheduleDate: "2027-02-22", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(48.00, 20), CreatedAt: now.Add(-time.Duration(17) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-18", Title: "Community Free Vaccination Drive", Subtitle: "Pediatrics Series", Description: "Zero-fee public immunization clinic", Category: "Pediatrics", Price: 0.00, Capacity: 50, Rating: 4.3, RatingCount: 28, ImageURL: "/samples/item-18.svg", Status: "active", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kabir Joshi", ScheduleDate: "2027-02-23", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(0.00, 50), CreatedAt: now.Add(-time.Duration(18) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-19", Title: "Dr. Kabir Joshi — Joint & Knee Care", Subtitle: "Orthopedics Series", Description: "Sports injury & ligament evaluation", Category: "Orthopedics", Price: 80.00, Capacity: 14, Rating: 4.8, RatingCount: 29, ImageURL: "/samples/item-19.svg", Status: "active", Location: "Orthopedics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Aarav Mehta", ScheduleDate: "2027-02-24", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(80.00, 14), CreatedAt: now.Add(-time.Duration(19) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-20", Title: "Spine & Posture Physiotherapy", Subtitle: "Orthopedics Series", Description: "Ergonomic back pain assessment camp", Category: "Orthopedics", Price: 55.00, Capacity: 20, Rating: 4.7, RatingCount: 30, ImageURL: "/samples/item-20.svg", Status: "active", Location: "Orthopedics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kavya Nair", ScheduleDate: "2027-02-05", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(55.00, 20), CreatedAt: now.Add(-time.Duration(20) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-21", Title: "Bone Density Screening", Subtitle: "Orthopedics Series", Description: "DEXA review and osteoporosis prevention", Category: "Orthopedics", Price: 65.00, Capacity: 16, Rating: 4.6, RatingCount: 31, ImageURL: "/samples/item-21.svg", Status: "active", Location: "Orthopedics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Vikram Rao", ScheduleDate: "2027-02-06", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(65.00, 16), CreatedAt: now.Add(-time.Duration(21) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-22", Title: "Runner's Gait & Ankle Clinic", Subtitle: "Orthopedics Series", Description: "Footwear & tendonitis biomechanical check", Category: "Orthopedics", Price: 70.00, Capacity: 12, Rating: 4.5, RatingCount: 32, ImageURL: "/samples/item-22.svg", Status: "active", Location: "Orthopedics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Sneha Iyer", ScheduleDate: "2027-02-07", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(70.00, 12), CreatedAt: now.Add(-time.Duration(22) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-23", Title: "Fracture Cast Follow-up", Subtitle: "Orthopedics Series", Description: "Post-op X-ray review and rehab plan", Category: "Orthopedics", Price: 50.00, Capacity: 18, Rating: 4.4, RatingCount: 33, ImageURL: "/samples/item-23.svg", Status: "active", Location: "Orthopedics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Ananya Das", ScheduleDate: "2027-02-08", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(50.00, 18), CreatedAt: now.Add(-time.Duration(23) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-24", Title: "Full-Capacity Zero-Slot Clinic", Subtitle: "Cardiology Series", Description: "Booked out 0-slot diagnostic fixture", Category: "Cardiology", Price: 95.00, Capacity: 0, Rating: 4.2, RatingCount: 34, ImageURL: "/samples/item-24.svg", Status: "active", Location: "Cardiology", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kabir Joshi", ScheduleDate: "2027-02-09", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(95.00, 0), CreatedAt: now.Add(-time.Duration(24) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-25", Title: "Expired Flu Camp 2025", Subtitle: "Pediatrics Series", Description: "Past registration deadline clinic event", Category: "Pediatrics", Price: 25.00, Capacity: 15, Rating: 4.0, RatingCount: 35, ImageURL: "/samples/item-25.svg", Status: "expired", Location: "Pediatrics", ExpiresAt: ptrTime(now.AddDate(0, 0, -7)), DoctorName: "Dr. Aarav Mehta", ScheduleDate: "2027-02-10", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(25.00, 15), CreatedAt: now.Add(-time.Duration(25) * time.Hour), UpdatedAt: now},
		{Slug: "clinic-26", Title: "Shoulder Mobility Rehab", Subtitle: "Orthopedics Series", Description: "Rotator cuff ultrasound and therapy plan", Category: "Orthopedics", Price: 62.00, Capacity: 16, Rating: 4.5, RatingCount: 36, ImageURL: "", Status: "active", Location: "Orthopedics", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), DoctorName: "Dr. Kavya Nair", ScheduleDate: "2027-02-11", Slots: []string{"09:30 AM", "11:30 AM", "04:00 PM"}, Variants: defaultVariants(62.00, 16), CreatedAt: now.Add(-time.Duration(26) * time.Hour), UpdatedAt: now},
	}

	for _, item := range items {
		_, _ = db.Collection("items").UpdateOne(
			ctx,
			bson.M{"slug": item.Slug},
			bson.M{"$setOnInsert": item},
			options.Update().SetUpsert(true),
		)
	}

	var demoUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "user@demo.local"}).Decode(&demoUser)
	var aliceUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "alice@demo.local"}).Decode(&aliceUser)

	cur, _ := db.Collection("items").Find(ctx, bson.M{}, options.Find().SetLimit(8))
	var seededItems []models.PrimaryItem
	if cur != nil {
		_ = cur.All(ctx, &seededItems)
		cur.Close(ctx)
	}

	statuses := []string{"pending", "confirmed", "cancelled", "completed", "pending", "confirmed", "completed", "cancelled"}
	for i, it := range seededItems {
		ref := fmt.Sprintf("MED-%04d", 1001+i)
		u := demoUser
		if i%2 == 1 {
			u = aliceUser
		}
		ci := now.AddDate(0, 0, i+1)
		co := now.AddDate(0, 0, i+3)
		score := 2
		if i == 2 {
			score = 0
		} else if i%2 == 1 {
			score = 3
		}
		rec := models.SecondaryRecord{
			ReferenceCode: ref,
			UserID:        u.ID,
			UserEmail:     u.Email,
			UserName:      u.Name,
			TargetID:      it.ID,
			TargetTitle:   it.Title,
			VariantLabel:  "Standard",
			Quantity:      1,
			UnitPrice:     it.Price,
			TotalPrice:    it.Price,
			CheckIn:       &ci,
			CheckOut:      &co,
			Status:        statuses[i%len(statuses)],
			Progress:      (i % 3) * 33,
			QuizScore:     score,
			QuizSubmitted: i%2 == 0,
			CreatedAt:     now.Add(-time.Duration(i+1) * time.Hour),
			UpdatedAt:     now,
		}
		_, _ = db.Collection("records").UpdateOne(
			ctx,
			bson.M{"referenceCode": ref},
			bson.M{"$setOnInsert": rec},
			options.Update().SetUpsert(true),
		)
	}

	auditCount, _ := db.Collection("audit_logs").CountDocuments(ctx, bson.M{})
	if auditCount == 0 {
		var logs []interface{}
		for i := 1; i <= 26; i++ {
			logs = append(logs, models.AuditLog{
				ID:         primitive.NewObjectID(),
				ActorEmail: "admin@demo.local",
				ActorRole:  "admin",
				Action:     fmt.Sprintf("seed_event_%02d", i),
				Resource:   "clinic",
				Details:    fmt.Sprintf("Seeded audit fixture #%02d", i),
				CreatedAt:  now.Add(-time.Duration(i) * time.Minute),
			})
		}
		_, _ = db.Collection("audit_logs").InsertMany(ctx, logs)
	}

	log.Printf("[Seed] Ready: %d items, 4 accounts, %d audit logs", len(items), 26)
	return nil
}