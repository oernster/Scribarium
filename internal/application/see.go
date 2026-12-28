package application

// The pages one subject leads to in another. Each ID is one that is built in. What was chosen or
// left elsewhere stays.

// SeeObject shows an object's page; SeeKind that of a kind; SeeFamily that of a family.
func (d *Desk) SeeObject(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Object = Collection, OneObject, id
}

func (d *Desk) SeeKind(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Kind = Collection, OneKind, id
}

func (d *Desk) SeeFamily(id string) {
	d.page.Subject, d.page.Collection.View, d.page.Collection.Family = Collection, OneFamily, id
}

// SeeMechanism shows a mechanism at the first of its stages.
func (d *Desk) SeeMechanism(id string) {
	d.page.Subject, d.page.Mechanisms = Mechanisms, MechanismsAt{View: OneMechanism, Mechanism: id}
}

// SeeMoment shows a moment's page.
func (d *Desk) SeeMoment(id string) {
	d.page.Subject, d.page.Timeline.View, d.page.Timeline.Moment = Timeline, OneMoment, id
}

// SeeMaker shows the page of a person or a firm.
func (d *Desk) SeeMaker(id string) {
	d.page.Subject, d.page.Makers = Makers, MakersAt{View: OneMaker, Maker: id, Craft: d.page.Makers.Craft}
}

// SeeInk shows an ink's page; SeeSurface that of a surface.
func (d *Desk) SeeInk(id string) {
	d.page.Subject, d.page.Inks = Inks, InksAt{View: OneInk, Ink: id}
}

func (d *Desk) SeeSurface(id string) {
	d.page.Subject, d.page.Surfaces = Surfaces, SurfacesAt{View: OneSurface, Surface: id}
}

// SeePrinciple shows a principle's page; SeePencilGrades the chart of the leads.
func (d *Desk) SeePrinciple(id string) {
	d.page.Subject, d.page.Science = Science, ScienceAt{View: OnePrinciple, Principle: id}
}

func (d *Desk) SeePencilGrades() { d.page.Subject, d.page.Science.View = Science, PencilGrades }

// SeeExperiment shows an experiment as it was left (FR-009).
func (d *Desk) SeeExperiment(v LaboratoryView) {
	d.page.Subject, d.page.Laboratory.View = Laboratory, v
}

// Experiment is the page of the one that a principle names; false for none.
func Experiment(id string) (LaboratoryView, bool) {
	v, ok := map[string]LaboratoryView{"rise": CapillaryRise, "flow": ChannelFlow, "bending": StripBending}[id]
	return v, ok
}
