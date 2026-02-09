import React from 'react';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'outline';
  size?: 'sm' | 'md' | 'lg';
  href?: string;
  target?: string;
  rel?: string;
}

export default function Button({ 
  variant = 'primary', 
  size = 'md', 
  href, 
  target,
  rel,
  children, 
  className = '', 
  ...props 
}: ButtonProps) {
  const baseClasses = 'inline-flex items-center justify-center font-sans font-normal transition-all duration-200 will-change-transform focus-visible:outline-2 focus-visible:outline-offset-2 disabled:cursor-not-allowed disabled:opacity-50';
  
  const variants = {
    primary: 'bg-accent-300 text-base-50 hover:bg-accent-500 focus-visible:bg-accent-500',
    secondary: 'bg-base-100 text-base-900 hover:bg-base-200 focus-visible:bg-base-200',
    outline: 'border border-base-200 text-base-900 hover:bg-base-100 hover:text-accent-300 focus-visible:bg-base-100'
  };

  const sizes = {
    sm: 'h-[28px] px-3 text-[12px] leading-[100%] tracking-tight',
    md: 'h-[34px] px-4 text-[13px] leading-[100%] tracking-tight',
    lg: 'h-[42px] px-6 text-[15px] leading-[100%] tracking-tight'
  };

  const classes = `${baseClasses} ${variants[variant]} ${sizes[size]} ${className}`.trim();

  if (href) {
    return (
      <a 
        href={href} 
        target={target}
        rel={rel}
        className={classes}
      >
        {children}
      </a>
    );
  }

  return (
    <button className={classes} {...props}>
      {children}
    </button>
  );
}
