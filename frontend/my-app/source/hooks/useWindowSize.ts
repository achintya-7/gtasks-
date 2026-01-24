import { useStdout } from 'ink';
import { useState, useEffect } from 'react';

export interface WindowSize {
	width: number;
	height: number;
}

export function useWindowSize(): WindowSize {
	const { stdout } = useStdout();
	const [size, setSize] = useState<WindowSize>({
		width: stdout.columns || 80,
		height: stdout.rows || 24,
	});

	useEffect(() => {
		const updateSize = () => {
			setSize({
				width: stdout.columns || 80,
				height: stdout.rows || 24,
			});
		};

		// Update on resize
		if (stdout.on) {
			stdout.on('resize', updateSize);
		}

		// Initial size
		updateSize();

		return () => {
			if (stdout.off) {
				stdout.off('resize', updateSize);
			}
		};
	}, [stdout]);

	return size;
}

