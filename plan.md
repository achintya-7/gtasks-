# GTasks TUI Migration Plan

## Overview

Transform the current Cobra-based CLI into a full-screen interactive TUI using Charm libraries. The application will maintain all existing functionality (authentication, tasklist management, task CRUD operations) while providing a modern, keyboard-navigable interface.

## Architecture

### Technology Stack
- **Bubbletea**: TUI framework for building terminal applications
- **Lipgloss**: Styling library for terminal UI
- **Bubbles**: Reusable Bubbletea components (list, textinput, spinner, etc.)
- **Existing API layer**: Keep `api/` package unchanged (auth.go, tasks.go, tasklists.go)
- **Existing config/utils**: Keep `internal/` packages unchanged

### Application Flow

```mermaid
flowchart TD
    Start([Application Start]) --> CheckAuth{Authenticated?}
    CheckAuth -->|No| LoginView[Login View]
    CheckAuth -->|Yes| MainMenu[Main Menu View]
    
    LoginView --> AuthFlow[OAuth2 Flow]
    AuthFlow -->|Success| MainMenu
    AuthFlow -->|Error| ErrorView[Error View]
    
    MainMenu --> TaskListsView[Task Lists View]
    MainMenu --> SettingsView[Settings View]
    MainMenu --> LogoutAction[Logout Action]
    
    TaskListsView --> TaskListView[Task List Detail View]
    TaskListView --> TaskDetailView[Task Detail View]
    TaskListView --> CreateTaskView[Create Task Form]
    TaskListView --> EditTaskView[Edit Task Form]
    
    TaskDetailView --> TaskListView
    CreateTaskView --> TaskListView
    EditTaskView --> TaskListView
    
    SettingsView --> MainMenu
    LogoutAction --> LoginView
    ErrorView --> MainMenu
```

## Views and Screens

### 1. **Login View** (`ui/login.go`)
- Display welcome message
- Show "Login" button/option
- Handle OAuth2 flow (reuse existing `api.Login()`)
- Show loading spinner during authentication
- Display success/error messages

### 2. **Main Menu View** (`ui/menu.go`)
- List of available actions:
  - View Task Lists
  - Settings
  - Logout
- Navigation with arrow keys
- Enter to select

### 3. **Task Lists View** (`ui/tasklists.go`)
- Display all task lists in a scrollable list
- Show task list title
- Option to:
  - Select task list (Enter)
  - Create new task list (C key or menu option)
  - Delete task list (D key or menu option)
  - Update task list title (U key or menu option)
  - Return to main menu (Esc or Q)

### 4. **Task List Detail View** (`ui/tasks.go`)
- Header showing task list name
- Scrollable list of tasks
- Task display format:
  - Checkbox for completion status
  - Task title
  - Due date (if set)
  - Description preview
- Options:
  - Select task to view details (Enter)
  - Mark task as complete (Space or M key)
  - Create new task (C key or menu)
  - Delete task (D key)
  - Filter: Show all / Active only / Completed only (F key)
  - Sort: by due date / title / position (S key)
  - Return to task lists (Esc or Q)

### 5. **Task Detail View** (`ui/task_detail.go`)
- Full task information display:
  - Title
  - Description/Notes
  - Due date
  - Status
  - Created/Updated timestamps
- Options:
  - Edit task (E key)
  - Delete task (D key)
  - Mark complete/incomplete (Space)
  - Return to task list (Esc or Q)

### 6. **Create/Edit Task Form** (`ui/task_form.go`)
- Form fields:
  - Title (required)
  - Notes/Description
  - Due date (with date picker or text input)
- Navigation between fields (Tab/Shift+Tab)
- Save (Enter) and Cancel (Esc)

### 7. **Create Task List Form** (`ui/tasklist_form.go`)
- Simple form with title input
- Save and Cancel options

### 8. **Error View** (`ui/error.go`)
- Display error messages
- Option to return to previous view

## Data Flow

```mermaid
sequenceDiagram
    participant UI as TUI Views
    participant Model as Bubbletea Model
    participant API as api package
    participant Google as Google Tasks API
    
    UI->>Model: User Action
    Model->>API: GetService()
    API->>Google: API Request
    Google-->>API: Response
    API-->>Model: Data/Error
    Model->>UI: Update View
    UI->>UI: Render
```

## Implementation Structure

### File Organization

```
gtasks/
├── main.go                    # Entry point, initialize Bubbletea
├── ui/
│   ├── app.go                # Main app model and update/view functions
│   ├── login.go              # Login view
│   ├── menu.go               # Main menu view
│   ├── tasklists.go          # Task lists view
│   ├── tasks.go              # Task list detail view
│   ├── task_detail.go        # Individual task view
│   ├── task_form.go          # Create/edit task form
│   ├── tasklist_form.go      # Create/edit task list form
│   ├── error.go              # Error display
│   └── components/
│       ├── list.go           # Reusable list component
│       ├── form.go           # Reusable form components
│       └── styles.go         # Lipgloss style definitions
├── pkg/                      # Services
└── go.mod                    # Update dependencies
```

## Key Implementation Details

### 1. **Main App Model** (`ui/app.go`)
- State machine managing current view
- Navigation stack for back navigation
- Global state (service client, current tasklist, etc.)
- Message types for view transitions

### 2. **View State Management**
Each view will have its own model struct that implements:
- `Init()` - Initialize view
- `Update(msg tea.Msg)` - Handle messages
- `View()` - Render view

### 3. **Navigation System**
- Use message types to trigger view changes
- Maintain navigation history for back button
- Handle Esc key globally to go back

### 4. **API Integration**
- Reuse existing `api.GetService()`, `api.GetTaskLists()`, etc.
- Handle async operations with Bubbletea commands
- Show loading states during API calls

### 5. **Styling**
- Use Lipgloss for consistent styling
- Support light/dark terminal themes
- Define color scheme in `ui/components/styles.go`

### 6. **Keyboard Navigation**
- Arrow keys: Navigate lists/menus
- Enter: Select/Confirm
- Esc: Go back/Cancel
- Tab/Shift+Tab: Navigate form fields
- C: Create (context-dependent)
- D: Delete (context-dependent)
- E: Edit (context-dependent)
- Q: Quit/Go back
- Space: Toggle completion

## Migration Steps

1. **Setup Dependencies**
   - Add Bubbletea, Lipgloss, and Bubbles to `go.mod`
   - Remove Cobra and related dependencies

2. **Create UI Structure**
   - Set up base app model in `ui/app.go`
   - Create view interfaces and base components
   - Define style constants

3. **Implement Views**
   - Start with Login view (simplest)
   - Implement Main Menu
   - Build Task Lists view
   - Create Task List Detail view
   - Add Task Detail view
   - Implement forms for create/edit

4. **Wire Up Navigation**
   - Implement state machine for view transitions
   - Add keyboard handlers
   - Test navigation flow

5. **Polish and Testing**
   - Add loading states
   - Improve error handling
   - Test all CRUD operations
   - Verify OAuth flow works

6. **Cleanup**
   - Remove old `cmd/` package
   - Update `main.go`
   - Remove Cobra dependencies

## Dependencies to Add

```go
require (
    github.com/charmbracelet/bubbletea v0.25.0
    github.com/charmbracelet/lipgloss v0.9.1
    github.com/charmbracelet/bubbles v0.18.0
    // ... existing dependencies (remove cobra, viper, promptui)
)
```

## Benefits

- **Better UX**: Full-screen interactive interface
- **Faster Navigation**: No need to type commands repeatedly
- **Visual Feedback**: Immediate updates, loading states
- **Modern Interface**: Clean, styled terminal UI
- **Maintainability**: Clear separation of UI and business logic

