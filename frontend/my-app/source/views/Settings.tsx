import React, { useState } from 'react';
import { Box, Text, useInput } from 'ink';
import Gradient from 'ink-gradient';
import SelectInput from 'ink-select-input';
import chalk from 'chalk';
import { useWindowSize } from '../hooks/useWindowSize';
import { useRouter } from '../router/Router';

interface SettingOption {
    label: string;
    value: string;
}

export default function Settings(): React.JSX.Element {
    const { width, height } = useWindowSize();
    const { goBack } = useRouter();
    const [selectedTheme, setSelectedTheme] = useState('dark');
    const [autoSync, setAutoSync] = useState(true);
    const [notifications, setNotifications] = useState(true);

    const themeOptions: SettingOption[] = [
        { label: '🌙 Dark', value: 'dark' },
        { label: '☀️  Light', value: 'light' },
        { label: '🌈 Auto', value: 'auto' },
    ];

    const handleSelect = (item: SettingOption) => {
        setSelectedTheme(item.value);
    };

    useInput((input, key) => {
        if (input === 's' || input === 'S') {
            setAutoSync(!autoSync);
        }
        if (input === 'n' || input === 'N') {
            setNotifications(!notifications);
        }
        if (key.escape) {
            goBack();
        }
    });

    // Calculate content width (leave padding)
    const contentWidth = Math.min(width - 4, 60);
    const dividerLength = contentWidth;

    return (
        <Box
            flexDirection="column"
            width={width}
            height={height}
            padding={1}
            justifyContent="flex-start"
        >
            {/* Header with gradient */}
            <Box marginBottom={1} justifyContent="center">
                <Gradient name="retro">
                    <Text bold>⚙️  SETTINGS</Text>
                </Gradient>
            </Box>

            {/* Border box for main content */}
            <Box
                borderStyle="round"
                borderColor="cyan"
                paddingX={2}
                paddingY={1}
                flexDirection="column"
                width={contentWidth}
                alignSelf="center"
            >
                {/* Theme Selection */}
                <Box flexDirection="column" marginBottom={2}>
                    <Text bold color="cyan">
                        {chalk.bold.cyan('Theme:')}
                    </Text>
                    <Box marginTop={1}>
                        <SelectInput
                            items={themeOptions}
                            onSelect={handleSelect}
                            indicatorComponent={({ isSelected }) => (
                                <Text color={isSelected ? 'green' : 'gray'}>
                                    {isSelected ? '▶' : ' '}
                                </Text>
                            )}
                            itemComponent={({ isSelected, label }) => (
                                <Text color={isSelected ? 'green' : 'white'}>
                                    {label}
                                </Text>
                            )}
                        />
                    </Box>
                    <Box marginTop={1}>
                        <Text dimColor>
                            Current: {chalk.green(selectedTheme)}
                        </Text>
                    </Box>
                </Box>

                {/* Divider */}
                <Box>
                    <Text dimColor>
                        {chalk.dim('─'.repeat(dividerLength))}
                    </Text>
                </Box>

                {/* Auto Sync Toggle */}
                <Box flexDirection="column" marginTop={2} marginBottom={2}>
                    <Text bold color="yellow">
                        {chalk.bold.yellow('Auto Sync:')}
                    </Text>
                    <Box marginTop={1}>
                        <Text>
                            {autoSync ? (
                                <>
                                    <Text color="green">✓</Text>
                                    <Text> Enabled</Text>
                                </>
                            ) : (
                                <>
                                    <Text color="red">✗</Text>
                                    <Text> Disabled</Text>
                                </>
                            )}
                        </Text>
                    </Box>
                    <Box marginTop={1}>
                        <Text dimColor>
                            Press <Text bold>S</Text> to toggle
                        </Text>
                    </Box>
                </Box>

                {/* Divider */}
                <Box>
                    <Text dimColor>
                        {chalk.dim('─'.repeat(dividerLength))}
                    </Text>
                </Box>

                {/* Notifications Toggle */}
                <Box flexDirection="column" marginTop={2} marginBottom={2}>
                    <Text bold color="magenta">
                        {chalk.bold.magenta('Notifications:')}
                    </Text>
                    <Box marginTop={1}>
                        <Text>
                            {notifications ? (
                                <>
                                    <Text color="green">✓</Text>
                                    <Text> Enabled</Text>
                                </>
                            ) : (
                                <>
                                    <Text color="red">✗</Text>
                                    <Text> Disabled</Text>
                                </>
                            )}
                        </Text>
                    </Box>
                    <Box marginTop={1}>
                        <Text dimColor>
                            Press <Text bold>N</Text> to toggle
                        </Text>
                    </Box>
                </Box>
            </Box>

            {/* Footer */}
            <Box marginTop={1} flexDirection="column" width={contentWidth} alignSelf="center">
                <Text dimColor>
                    {chalk.dim('─'.repeat(dividerLength))}
                </Text>
                <Box marginTop={1} justifyContent="space-between">
                    <Text>
                        <Text bold color="gray">ESC</Text>
                        <Text dimColor> Back</Text>
                    </Text>
                    <Text>
                        <Text bold color="gray">Q</Text>
                        <Text dimColor> Quit</Text>
                    </Text>
                </Box>
            </Box>
        </Box>
    );
}

