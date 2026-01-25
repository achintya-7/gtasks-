import React, { useState, useEffect } from 'react';
import { Box, Text, useInput } from 'ink';
import Gradient from 'ink-gradient';
import chalk from 'chalk';
import { useWindowSize } from '../hooks/useWindowSize';
import { useRouter } from '../router/Router';
import { TaskGroup } from '../api/task_groups/api';

// Mock data for testing
const MOCK_TASK_GROUPS: TaskGroup[] = [
    {
        task_group_id: 'group-1',
        task_group_name: 'Personal',
        is_selected: true,
    },
    {
        task_group_id: 'group-2',
        task_group_name: 'Work',
        is_selected: false,
    },
    {
        task_group_id: 'group-3',
        task_group_name: 'Shopping',
        is_selected: true,
    },
    {
        task_group_id: 'group-4',
        task_group_name: 'Health & Fitness',
        is_selected: false,
    },
    {
        task_group_id: 'group-5',
        task_group_name: 'Projects',
        is_selected: false,
    },
];

interface TaskGroupItem {
    label: string;
    value: string;
    isSelected: boolean;
}

export default function TaskGroups(): React.JSX.Element {
    const { width, height } = useWindowSize();
    const { goBack } = useRouter();

    // Use mock data for now
    const [taskGroups, setTaskGroups] = useState<TaskGroup[]>(MOCK_TASK_GROUPS);
    const [localSelectedIds, setLocalSelectedIds] = useState<Set<string>>(new Set());
    const [focusedIndex, setFocusedIndex] = useState(0);
    const [hasChanges, setHasChanges] = useState(false);
    const [isSaving, setIsSaving] = useState(false);
    const [saveStatus, setSaveStatus] = useState<'idle' | 'success' | 'error'>('idle');

    // Initialize local state from task groups
    useEffect(() => {
        const selected = new Set(
            taskGroups.filter(g => g.is_selected).map(g => g.task_group_id)
        );
        setLocalSelectedIds(selected);
        setHasChanges(false);
    }, [taskGroups]);

    const items: TaskGroupItem[] = taskGroups.map(group => ({
        label: group.task_group_name,
        value: group.task_group_id,
        isSelected: localSelectedIds.has(group.task_group_id),
    }));

    const toggleSelection = (groupId: string) => {
        setLocalSelectedIds(prev => {
            const newSet = new Set(prev);
            if (newSet.has(groupId)) {
                newSet.delete(groupId);
            } else {
                newSet.add(groupId);
            }
            setHasChanges(true);
            setSaveStatus('idle');
            return newSet;
        });
    };

    const saveChanges = async () => {
        if (!hasChanges || isSaving) return;

        setIsSaving(true);
        setSaveStatus('idle');

        // Simulate API call with mock delay
        setTimeout(() => {
            // Update task groups with new selection state
            setTaskGroups(prev =>
                prev.map(group => ({
                    ...group,
                    is_selected: localSelectedIds.has(group.task_group_id),
                }))
            );
            setHasChanges(false);
            setIsSaving(false);
            setSaveStatus('success');

            // Clear success message after 2 seconds
            setTimeout(() => {
                setSaveStatus('idle');
            }, 2000);
        }, 500);
    };

    useInput((input, key) => {
        if (key.upArrow) {
            setFocusedIndex(prev => Math.max(0, prev - 1));
        } else if (key.downArrow) {
            setFocusedIndex(prev => Math.min(items.length - 1, prev + 1));
        } else if (input === ' ' || key.return) {
            if (items[focusedIndex]) {
                toggleSelection(items[focusedIndex].value);
            }
        } else if (input === 's' || input === 'S') {
            // Save changes
            saveChanges();
        } else if (key.escape) {
            if (hasChanges) {
                // Reset to original selection
                const selected = new Set(
                    taskGroups.filter(g => g.is_selected).map(g => g.task_group_id)
                );
                setLocalSelectedIds(selected);
                setHasChanges(false);
                setSaveStatus('idle');
            } else {
                goBack();
            }
        }
    });

    // Calculate widths:
    // - Outer padding: 1 on each side = 2 total
    // - Border box padding: 2 on each side = 4 total
    // - Content width: available space for text inside border box
    const outerPadding = 2; // 1 padding on each side
    const borderBoxPadding = 4; // 2 paddingX on each side
    const maxContentWidth = 60;
    const contentWidth = Math.min(width - outerPadding - borderBoxPadding, maxContentWidth);
    const borderBoxWidth = contentWidth + borderBoxPadding;
    const dividerLength = contentWidth;

    return (
        <Box
            flexDirection="column"
            width={width}
            height={height}
            padding={1}
            justifyContent="flex-start"
        >
            {/* Header */}
            <Box marginBottom={1} justifyContent="center">
                <Gradient name="retro">
                    <Text bold>📋 TASK GROUPS</Text>
                </Gradient>
            </Box>

            {/* Main content */}
            <Box
                borderStyle="round"
                borderColor="cyan"
                paddingX={2}
                paddingY={1}
                flexDirection="column"
                width={borderBoxWidth}
                alignSelf="center"
            >
                <Box marginBottom={2}>
                    <Text dimColor>
                        Select or deselect task groups using Space/Enter. Press <Text bold>S</Text> to save.
                    </Text>
                </Box>

                {/* Task Groups List */}
                <Box flexDirection="column">
                    {items.length === 0 ? (
                        <Box>
                            <Text dimColor>No task groups available</Text>
                        </Box>
                    ) : (
                        items.map((item, index) => (
                            <Box
                                key={item.value}
                                marginBottom={1}
                                flexDirection="row"
                                alignItems="center"
                                width="100%"
                            >
                                <Box width={3} flexShrink={0}>
                                    <Text color={index === focusedIndex ? 'green' : 'gray'}>
                                        {index === focusedIndex ? '▶' : ' '}
                                    </Text>
                                </Box>
                                <Box width={4} marginRight={1} flexShrink={0}>
                                    <Text color={item.isSelected ? 'green' : 'gray'}>
                                        {item.isSelected ? '[✓]' : '[ ]'}
                                    </Text>
                                </Box>
                                <Box flexGrow={1}>
                                    <Text
                                        color={
                                            index === focusedIndex
                                                ? 'green'
                                                : item.isSelected
                                                    ? 'cyan'
                                                    : 'white'
                                        }
                                    >
                                        {item.label}
                                    </Text>
                                </Box>
                            </Box>
                        ))
                    )}
                </Box>

                {/* Status messages */}
                {isSaving && (
                    <Box marginTop={2}>
                        <Text color="yellow">Saving...</Text>
                    </Box>
                )}

                {saveStatus === 'success' && !isSaving && (
                    <Box marginTop={2}>
                        <Text color="green">✓ Saved successfully</Text>
                    </Box>
                )}

                {hasChanges && !isSaving && saveStatus === 'idle' && (
                    <Box marginTop={2}>
                        <Text color="yellow" bold>
                            ⚠ You have unsaved changes
                        </Text>
                    </Box>
                )}

                {/* Selection summary */}
                <Box marginTop={2}>
                    <Text dimColor>
                        {chalk.dim('─'.repeat(dividerLength))}
                    </Text>
                </Box>
                <Box marginTop={1}>
                    <Text dimColor>
                        Selected: <Text color="cyan">{localSelectedIds.size}</Text> of <Text color="cyan">{items.length}</Text> groups
                    </Text>
                </Box>
            </Box>

            {/* Footer */}
            <Box marginTop={1} flexDirection="column" width={borderBoxWidth} alignSelf="center">
                <Text dimColor>
                    {chalk.dim('─'.repeat(dividerLength))}
                </Text>
                <Box marginTop={1} justifyContent="space-between">
                    <Text>
                        <Text bold color="gray">↑↓</Text>
                        <Text dimColor> Navigate</Text>
                    </Text>
                    <Text>
                        <Text bold color="gray">SPACE/ENTER</Text>
                        <Text dimColor> Toggle</Text>
                    </Text>
                    <Text>
                        <Text bold color="gray">S</Text>
                        <Text dimColor> Save</Text>
                    </Text>
                    <Text>
                        <Text bold color="gray">ESC</Text>
                        <Text dimColor> Back</Text>
                    </Text>
                </Box>
            </Box>
        </Box>
    );
}

