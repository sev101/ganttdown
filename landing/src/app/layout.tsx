import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Ganttdown - Gantt Charts from Markdown",
  description: "A lightweight CLI tool that generates beautiful Gantt charts from GitHub-Flavored Markdown task lists. Fast, simple, and developer-friendly.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className="mx-auto min-h-screen max-w-[1920px] scroll-smooth">
      <body className="mx-auto flex flex-col overflow-x-clip antialiased bg-base-50 text-base-900">
        {children}
      </body>
    </html>
  );
}
