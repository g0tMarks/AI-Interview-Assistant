import Nav from "@/components/Nav";
import Hero from "@/components/Hero";
import InsightStrip from "@/components/InsightStrip";
import ValueProps from "@/components/ValueProps";
import WaitlistForm from "@/components/WaitlistForm";
import StudentList from "@/components/StudentList";

export default function Page() {
  return (
    <>
      <Nav />
      <main>
        <Hero />
        <InsightStrip />
        <ValueProps />
        <section
          id="waitlist"
          className="px-6 py-32 max-w-2xl mx-auto text-center"
        >
          <p className="text-xs uppercase tracking-widest text-muted mb-6 font-medium">
            early access
          </p>
          <h2 className="text-5xl font-light leading-tight mb-6">
            be first in line
          </h2>
          <p className="text-base text-muted mb-10 leading-relaxed">
            Microviva is coming soon. Join the waitlist and we&apos;ll let you
            know when it&apos;s ready.
          </p>
          <WaitlistForm />
        </section>
        <section className="px-6 pb-24 max-w-2xl mx-auto">
          <h3 className="text-3xl font-light mb-6">students</h3>
          <StudentList />
        </section>
      </main>
      <footer className="border-t px-6 py-8 text-center text-xs text-muted"
        style={{ borderColor: "var(--border)" }}>
        © {new Date().getFullYear()} Microviva. All rights reserved.
      </footer>
    </>
  );
}
