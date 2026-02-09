import type { Metadata } from "next";
import { GeistSans } from "geist/font/sans";
import { GeistMono } from "geist/font/mono";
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
    <html lang="en" className={`${GeistSans.variable} ${GeistMono.variable} mx-auto min-h-screen max-w-[1920px] scroll-smooth`}>
      <body className="mx-auto flex flex-col overflow-x-clip antialiased bg-base-50 text-base-900 font-sans">
        {children}
      </body>
    </html>
  );
}
