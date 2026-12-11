interface Props {
    name: string;
    label: string;
    type?: string;
    autoComplete?: string;
    error?: string;
}

export default function AuthField({ name, label, type = 'text', autoComplete, error }: Props) {
    return (
        <div className="flex flex-col gap-1.5">
            <label htmlFor={name} className="text-sm font-medium">
                {label}
            </label>
            <input
                id={name}
                name={name}
                type={type}
                autoComplete={autoComplete}
                className="rounded-md border border-[#19140035] bg-white px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:bg-[#161615] dark:focus:border-[#EDEDEC]"
            />
            {error && <p className="text-sm text-red-600">{error}</p>}
        </div>
    );
}
