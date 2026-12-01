package models

import "time"

const (
	FactrakSurveyCourseFormatInPerson = "in-person"
	FactrakSurveyCourseFormatHybrid   = "hybrid"
	FactrakSurveyCourseFormatRemote   = "remote"
)

const (
	FactrakSurveySemesterSeasonFall        = "fall"
	FactrakSurveySemesterSeasonWinterStudy = "winter-study"
	FactrakSurveySemesterSeasonSpring      = "spring"
)

// most to least sure
const (
	CourseLinkVerificationSourceAuthorConfirmed = "author_confirmed" // set by the author
	CourseLinkVerificationSourceVerified        = "verified"         // term and professor matched
	CourseLinkVerificationSourceConfirmed       = "confirmed"        // professor taught the course
	CourseLinkVerificationSourceHistorical      = "historical"       // professor predates the catalog
	CourseLinkVerificationSourceMismatch        = "mismatch"         // professor never taught the course
)

// FactrakSurvey Schema
type FactrakSurvey struct {
	BaseSchema

	// Belongs to user (student)
	UserID uint  `gorm:"index:index_factrak_surveys_on_user_id;not null" json:"userID"`
	User   *User `json:"user,omitempty"`

	// Belongs to professor
	ProfessorID uint  `gorm:"index:index_factrak_surveys_on_professor_id;not null" json:"professorID"`
	Professor   *User `gorm:"foreignkey:ProfessorID" json:"professor,omitempty"`

	// Belongs to course
	CourseID uint    `gorm:"index:index_factrak_surveys_on_course_id;not null" json:"courseID"`
	Course   *Course `json:"course,omitempty"`

	CourseCanonicalID            *uint            `gorm:"index:index_factrak_surveys_on_course_canonical_id" json:"canonicalCourseID,omitempty"`
	CourseCanonical              *CourseCanonical `json:"canonicalCourse,omitempty"`
	CourseOfferingID             *uint            `gorm:"index:index_factrak_surveys_on_course_offering_id" json:"offeringID,omitempty"`
	CourseOffering               *CourseOffering  `json:"offering,omitempty"`
	UserCourseID                 *uint            `gorm:"index:index_factrak_surveys_on_user_course_id" json:"userCourseID,omitempty"`
	CourseLinkVerificationSource string           `gorm:"size:32;index:index_factrak_surveys_on_course_link_verification_source" json:"courseLinkVerificationSource,omitempty" enums:",author_confirmed,verified,confirmed,historical,mismatch"`

	WouldRecommendCourse *bool   `json:"wouldRecommendCourse"`
	CourseWorkload       *int    `json:"courseWorkload"`
	CourseStimulating    *int    `json:"courseStimulating"`
	WouldTakeAnother     *bool   `json:"wouldTakeAnother"`
	Approachability      *int    `json:"approachability"`
	LeadLecture          *int    `json:"leadLecture"`
	PromoteDiscussion    *int    `json:"promoteDiscussion"`
	OutsideHelpfulness   *int    `json:"outsideHelpfulness"`
	MentalHealthSupport  *int    `json:"mentalHealthSupport"`
	Comment              string  `gorm:"size:65535" json:"comment"`
	Flagged              bool    `json:"flagged"`
	GradeReceived        *string `json:"gradeReceived"`

	// Course info data
	SemesterSeason *string `json:"semesterSeason"` // Fall, Winter Study, Spring
	SemesterYear   *int    `json:"semesterYear"`
	CourseFormat   *string `json:"courseFormat"` // Remote, Hybrid, In-Person

	// Has many agreements
	Agreements []*FactrakAgreement `json:"agreements,omitempty"`

	// Not looked at by GORM, just for returning in JSON
	TotalAgree    int `gorm:"-" json:"totalAgree"`
	TotalDisagree int `gorm:"-" json:"totalDisagree"`

	// Pass the created time: not looked at by GORM
	CreatedTime time.Time `gorm:"-" json:"createdTime"`

	// Pass if the client agreed with the survey; not looked at by GORM.
	// True means user agreed, false means user disagreed, and null/missing means user does not have any
	// agreement/disagreement.
	ClientAgreement *bool `gorm:"-" json:"clientAgreement,omitempty"`
}

func (*FactrakSurvey) TableName() string {
	return "factrak_surveys"
}

func NewFactrakSurvey(id uint) *FactrakSurvey {
	return &FactrakSurvey{
		BaseSchema: BaseSchema{
			ID: id,
		},
	}
}

// Again, I hate hooks but this is the best way.
// This populates the createdTime field: please don't use this field for database updates.
func (m *FactrakSurvey) AfterFind() (err error) {
	m.CreatedTime = m.CreatedAt
	return
}
