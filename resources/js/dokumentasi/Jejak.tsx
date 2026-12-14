// Jejak seismograf: satu-satunya motif identitas. Statis, hanya penanda subjek (gempa), bukan data.
export function Jejak() {
    return (
        <svg
            aria-hidden="true"
            className="block h-12 w-full text-aksen"
            viewBox="0 0 960 48"
            preserveAspectRatio="none"
            fill="none"
        >
            <path
                d="M0 24 L60 23 L110 25 L170 23.5 L230 24.5 L290 23 L350 25 L410 24 L470 23 L520 24.5 L560 22 L585 30 L598 4 L612 44 L626 10 L640 38 L654 17 L668 31 L684 21 L702 27 L724 23 L760 25 L820 23.5 L880 24.5 L960 24"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinejoin="round"
                vectorEffect="non-scaling-stroke"
            />
        </svg>
    );
}
