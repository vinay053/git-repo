const API_URL = "http://localhost:8080";

function trackerApp() {
    return {
        currentTab: 'dashboard',
        students: [],
        activities: [],
        selectedActivity: null,
        currentReport: [],
        forms: {
            student: { roll_number: '', name: '', details: '' },
            activity: { title: '', category: 'Lab', deadline: '', description: '' }
        },

        async init() {
            await this.fetchStudents();
            await this.fetchActivities();
        },

        // --- STUDENT MANAGEMENT ---
        async fetchStudents() {
            try {
                const response = await fetch(`${API_URL}/students`);
                this.students = await response.json();
            } catch (err) {
                console.error("Failed fetching rosters", err);
            }
        },

        async addStudent() {
            try {
                const res = await fetch(`${API_URL}/students`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(this.forms.student)
                });
                if (res.ok) {
                    this.forms.student = { roll_number: '', name: '', details: '' };
                    await this.fetchStudents();
                    if (this.selectedActivity) await this.fetchReport();
                }
            } catch (err) {
                console.error(err);
            }
        },

        async deleteStudent(id) {
            try {
                const res = await fetch(`${API_URL}/students/${id}`, { method: 'DELETE' });
                if (res.ok) {
                    await this.fetchStudents();
                    if (this.selectedActivity) await this.fetchReport();
                }
            } catch (err) {
                console.error(err);
            }
        },

        // --- ACTIVITY MANAGEMENT ---
        async fetchActivities() {
            try {
                const response = await fetch(`${API_URL}/activities`);
                this.activities = await response.json();
                if (this.activities.length > 0 && !this.selectedActivity) {
                    this.selectActivity(this.activities[0]);
                }
            } catch (err) {
                console.error(err);
            }
        },

        async addActivity() {
            try {
                const res = await fetch(`${API_URL}/activities`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(this.forms.activity)
                });
                if (res.ok) {
                    const newAct = await res.json();
                    this.forms.activity = { title: '', category: 'Lab', deadline: '', description: '' };
                    await this.fetchActivities();
                    this.selectActivity(newAct);
                }
            } catch (err) {
                console.error(err);
            }
        },

        async selectActivity(activity) {
            this.selectedActivity = activity;
            await this.fetchReport();
        },

        // --- COMPLETION TRACKER RECONCILIATION ENGINE ---
        async fetchReport() {
            if (!this.selectedActivity) return;
            try {
                const res = await fetch(`${API_URL}/activities/${this.selectedActivity.id}/report`);
                this.currentReport = await res.json();
            } catch (err) {
                console.error(err);
            }
        },

        async toggleCompletion(row) {
            try {
                if (row.completed) {
                    // Undo operation
                    const res = await fetch(`${API_URL}/completions?student_id=${row.student_id}&activity_id=${this.selectedActivity.id}`, {
                        method: 'DELETE'
                    });
                    if (res.ok) await this.fetchReport();
                } else {
                    // Mark complete operation
                    const res = await fetch(`${API_URL}/completions`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({
                            student_id: row.student_id,
                            activity_id: this.selectedActivity.id,
                            notes: 'Completed via Admin Dashboard'
                        })
                    });
                    if (res.ok) await this.fetchReport();
                }
            } catch (err) {
                console.error(err);
            }
        }
    };
}