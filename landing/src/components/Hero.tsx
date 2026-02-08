import Button from './ui/Button';
import CodeSnippet from './ui/CodeSnippet';

export default function Hero() {
  const installCommand = "curl -sSL \n  https://raw.githubusercontent.com/sev101/ganttdown/main/scripts/install.sh | bash";

  return (
    <section className="relative mx-auto w-full bg-transparent px-4 first:mt-4 lg:mt-12 lg:px-9 lg:min-h-[420px]">
      <div className="mx-auto max-w-7xl px-4 w-full">
        <div className="grid grid-cols-12 gap-6 mt-4 lg:mt-8">
          {/* Left side - Text Content (centered on mobile) */}
      <div className="col-span-7 flex flex-col items-center justify-center text-center">
            <div className="flex flex-col gap-y-6 lg:gap-y-8">
              <div className="text-pretty font-mono text-[14px] leading-[100%] tracking-tighter invisible inline-flex items-center uppercase gap-3 pt-4">
                <div className="size-2 transform-gpu rounded-full border border-accent-300 bg-accent-300"></div>
                <p className="whitespace-nowrap text-foreground font-mono text-[12px] leading-[100%] tracking-tight uppercase text-accent-300">Open Source</p>
              </div>

              <h1 className="text-foreground font-normal text-[40px] leading-[100%] tracking-tightest lg:text-6xl 2xl:text-7xl">
                Gantt charts<br/>from Markdown
              </h1>

              <div className="flex flex-col gap-y-4 lg:max-w-[600px] lg:gap-y-6">
                <p className="font-mono text-[16px] leading-[120%] tracking-tightest lg:text-[18px] lg:tracking-tighter text-base-400 text-balance">
                  A lightweight CLI tool that generates beautiful Gantt charts from GitHub-Flavored Markdown task lists.
                </p>
                <p className="font-mono text-[16px] leading-[120%] tracking-tightest lg:text-[18px] lg:tracking-tighter text-base-400 text-balance">
                  Fast, simple, and developer-friendly. Transform your project planning into visual timelines in seconds.
                </p>
              </div>

              <div className="lg:max-w-[600px]">
                <Button size="lg" href="#examples" className="group">
                  View Examples <span className="ml-2 size-[13px] transition-transform duration-200 group-hover:rotate-45">→</span>
                </Button>
              </div>
            </div>
          </div>

          {/* Right side - Install Command (wider to wrap) */}
          <div className="col-span-5 flex items-center justify-center lg:justify-start">
            <div className="w-full max-w-md lg:max-w-lg">
              <div className="flex flex-col gap-y-2">
                <p className="font-mono text-[12px] leading-[100%] tracking-tight uppercase text-base-400">One-line install:</p>
                <CodeSnippet code={installCommand} />
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
