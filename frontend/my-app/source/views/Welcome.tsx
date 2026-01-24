import React from 'react';
import { Box, Text } from 'ink';
import { useWindowSize } from '../hooks/useWindowSize';
import { useAppContext } from '../context/AppContext';

export default function Welcome(): React.JSX.Element {
    const { width, height } = useWindowSize();
    const { name = 'Stranger' } = useAppContext();

    return (
        <Box
            flexDirection="column"
            width={width}
            height={height}
            justifyContent="center"
            alignItems="center"
            padding={2}
        >
            <Box flexDirection="column" alignItems="center">
                <Text>
                    Hello, <Text color="green">{name}</Text>
                </Text>
                <Box marginTop={2}>
                    <Text dimColor>
                        Press <Text bold>S</Text> to open Settings
                    </Text>
                </Box>
            </Box>
        </Box>
    );
}

