export default function Footer() {
  return (
    <footer className="border-t border-base-200 bg-base-50">
      <div className="mx-auto max-w-7xl px-4 lg:px-9 py-12">
        {/* Copyright */}
        <div className="flex justify-center">
          <p className="font-sans text-[12px] text-base-400">
            @Ganttdown {new Date().getFullYear()}. All rights reserved.
          </p>
        </div>
      </div>
    </footer>
  );
}
