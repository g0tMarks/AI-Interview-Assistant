// Next.js directive — tells Next this component runs in the browser, not on the server.
// Needed because we use browser APIs (fetch) and React hooks (useState, useEffect).
"use client";

// Pull in the two hooks we need from React.
// useState: to store data that can change over time.
// useEffect: to run side effects (like fetching data) after render.
import { useEffect, useState } from "react";

// Define the shape of a student object.
// This is a TypeScript type — it doesn't exist at runtime, it's just a contract for the compiler.
// Without this, TypeScript wouldn't know what fields to expect on each student.
type Student = {
  // Unique identifier for each student — used as the React list key.
  studentId: string;
  // The name we show in the UI.
  displayName: string;
  // The email we show in the UI.
  email: string;
};

// A React component is just a function that returns JSX.
// `export default` means other files can import this component.
export default function StudentList() {
  // students: the array we'll render.
  // setStudents: the function to update it.
  // <Student[]>: TypeScript knows this is an array of Students.
  // []: starts empty — we haven't fetched yet.
  const [students, setStudents] = useState<Student[]>([]);

  // Starts as true because we're always fetching on mount.
  // Used to show a loading message while we wait.
  const [loading, setLoading] = useState(true);

  // Starts as empty string (no error).
  // If something goes wrong, we store the message here.
  const [error, setError] = useState("");

  // Runs after the component first renders.
  // The function we pass is the "effect" — the side effect to run.
  useEffect(() => {
    // Defined inside useEffect to keep it scoped here.
    // async because we need to use await inside it.
    // (useEffect itself can't be async — it must return cleanup or nothing.)
    async function fetchStudents() {
      // Wrap in try/catch because fetch can fail (network error, server down, etc.)
      try {
        // Call the API. fetch() returns a Promise, so we await it.
        // res is the raw HTTP response — not the data yet.
        const res = await fetch("/api/students");

        // res.ok is true for 2xx status codes, false for 4xx/5xx.
        // If the server returned an error, we throw manually
        // because fetch() itself doesn't throw on bad status codes.
        if (!res.ok) {
          throw new Error("Failed to load students.");
        }

        // .json() parses the response body as JSON.
        // Also returns a Promise, so we await it too.
        // We tell TypeScript this will be a Student array.
        const data: Student[] = await res.json();

        // Store the fetched students in state.
        // This triggers a re-render with the new data.
        setStudents(data);
      } catch {
        // Catches both network errors and our manual throw above.
        // Store a user-friendly error message in state.
        setError("Could not load students right now.");
      } finally {
        // Runs whether the fetch succeeded or failed.
        // We're done loading either way — hide the loading message.
        setLoading(false);
      }
    }

    // Call the async function.
    // `void` explicitly discards the returned Promise.
    // This avoids a lint warning about unhandled promises in useEffect.
    void fetchStudents();
    // The dependency array. Empty [] means: run this effect once, on mount only.
    // If we put [someVar] here, it would re-run whenever someVar changed.
  }, []);

  // --- Early returns — render different UI depending on state ---
  // React renders whatever the function returns. These early returns short-circuit the normal render.

  if (loading) {
    // Show this while waiting for fetch.
    return <p className="text-sm text-muted">Loading students...</p>;
  }

  if (error) {
    // Show the error message if fetch failed.
    // {error} renders the string stored in state.
    return <p className="text-sm" style={{ color: "#c0392b" }}>{error}</p>;
  }

  if (students.length === 0) {
    // Fetch succeeded but the array was empty.
    return <p className="text-sm text-muted">No students found.</p>;
  }

  // --- Main render — we have students, show them ---

  return (
    // An unordered list. Tailwind classes handle spacing and alignment.
    <ul className="space-y-3 text-left">
      // .map() transforms each student object into a JSX element.
      // This is standard JavaScript array mapping inside JSX.
      {students.map((student) => (
        <li
          // key is required by React when rendering lists.
          // It helps React track which item is which across re-renders.
          // Must be unique and stable — studentId is perfect for this.
          key={student.studentId}
          // Tailwind: adds a border and padding.
          className="border p-4"
          // Uses a CSS variable for the border colour
          // so it respects the app's theme (light/dark mode, etc).
          style={{ borderColor: "var(--border)" }}
        >
          {/* Render the student's name. */}
          <p className="font-medium">{student.displayName}</p>
          {/* Render the email, smaller and muted. */}
          <p className="text-sm text-muted">{student.email}</p>
        </li>
      ))}
    </ul>
  );
}
