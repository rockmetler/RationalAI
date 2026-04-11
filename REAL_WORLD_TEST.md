# Real-World Semantic Edit Loop Test

**Objective:** Validate the full semantic edit loop with realistic code modifications

**Scenario:** Build a multi-entity Task/Comment API, user makes real edits, apply semantic changes

---

## Test Workflow

### Setup: Generate Multi-Entity Project
1. Create Request with Task + Comment entities
2. Generate initial REST API
3. Commit to git

### User Modifications (Realistic)
1. Add logging to handler functions
2. Add error handling wrapper
3. Add authentication check
4. Add metrics collection

### Semantic Edit 1: Add Field to Entity
- **User Request:** "add due_date field to Task"
- **Expected:** Task model updated, handlers updated, schema updated
- **Verify:** User edits preserved, compilation succeeds

### Semantic Edit 2: Add New Relationship
- **User Request:** "add user_id field to Comment to track author"
- **Expected:** Comment model updated with user_id, schema updated
- **Verify:** User edits preserved, compilation succeeds

### Final Verification
- ✅ All entities have correct fields
- ✅ All handlers exist and compile
- ✅ User modifications survived regeneration
- ✅ Schema.sql has correct tables
- ✅ Git history is clean

---

## Success Metrics

| Metric | Target | How to Verify |
|--------|--------|---------------|
| User edits preserved | 100% | Grep for user comments in final handlers.go |
| Compilation succeeds | Always | `go build` exits 0 |
| Field additions work | Yes | Check models.go has new fields |
| Merge conflicts | 0 | `git status` clean |
| Git history | Clean | No merge commits, linear history |

---

## Implementation: TestRealWorldSemanticEdits

Create test in `engine/e2e_test.go`:

```go
func TestRealWorldSemanticEdits(t *testing.T) {
    tmpDir := t.TempDir()

    // 1. Setup: Multi-entity project
    t.Log("=== Real-World Test: Multi-Entity API ===")
    req1 := createMultiEntityRequest()
    orch := NewOrchestrator(tmpDir, "realworld-api", "REST", []string{})
    orch.initGit()
    orch.generateFiles(req1)
    
    // 2. User Modifications
    t.Log("Step 1: User makes realistic edits")
    addUserEditsToHandlers(tmpDir)
    addUserEditsToModels(tmpDir)
    
    // 3. Semantic Edit 1: Add due_date to Task
    t.Log("Step 2: Semantic Edit - add due_date field to Task")
    req2 := createMultiEntityRequest()
    task := req2.GetEntity("Task")
    task.AddField("due_date", "date")
    
    editedFiles := collectEditedFiles(tmpDir)
    orch.RegenerateWithEdits(req1, req2, editedFiles)
    
    // Verify
    verifyUserEditsPreserved(tmpDir)
    verifyTaskHasDueDate(tmpDir)
    verifyCompilation(tmpDir)
    
    // 4. Semantic Edit 2: Add user_id to Comment
    t.Log("Step 3: Semantic Edit - add user_id to Comment")
    req3 := createMultiEntityRequest()
    req3.GetEntity("Task").AddField("due_date", "date")
    comment := req3.GetEntity("Comment")
    comment.AddField("user_id", "uuid")
    
    editedFiles = collectEditedFiles(tmpDir)
    orch.RegenerateWithEdits(req2, req3, editedFiles)
    
    // Verify
    verifyUserEditsPreserved(tmpDir)
    verifyCommentHasUserId(tmpDir)
    verifyCompilation(tmpDir)
    
    t.Log("✅ Real-world test PASSED")
}
```

---

## Manual Testing Checklist

If running manually:

```bash
# 1. Generate project
cd /tmp
mkdir task-api && cd task-api
rational generate --entities Task,Comment

# 2. User edits handlers
vim handlers.go
# Add: custom logging, error handling, metrics

# 3. Semantic change
rational edit --intent "add due_date field to Task"

# 4. Verify
git log --oneline  # See clean history
go build            # Verify compilation
grep "custom log"   handlers.go  # Verify edits preserved
grep "DueDate"      models.go    # Verify field added

# 5. Second semantic change
rational edit --intent "add user_id field to Comment to track author"

# Repeat verification
```

---

## Expected Outcomes

### Code Quality
- ✅ Generated models have proper Go types (string, int, *time.Time)
- ✅ Generated handlers have correct function signatures
- ✅ Schema.sql has proper CREATE TABLE statements
- ✅ All functions capitalize properly (Id, Title, DueDate, etc.)

### User Experience
- ✅ User edits never lost during regeneration
- ✅ Semantic changes apply cleanly
- ✅ Minimal git commits (1 per semantic edit)
- ✅ Clear console output showing what changed
- ✅ Compilation always succeeds

### Data Integrity
- ✅ Models reflect exact entities from Request
- ✅ Fields match exactly (name, type, JSON tags)
- ✅ Handlers exist for each endpoint
- ✅ Database schema matches models

---

## Risk Checklist

- [ ] Hardcoded generator functions (GenerateHandlers, GenerateSchema) may not respect Request
  - **Impact:** Generated code won't change when Request changes
  - **Mitigation:** Complete Phase 8 parameterization work
  
- [ ] Merge strategy doesn't handle all Go code patterns
  - **Impact:** User edits might not be detected properly
  - **Mitigation:** AST-based matching covers function bodies; test with real code

- [ ] Field name capitalization inconsistencies
  - **Impact:** JSON tags won't match field names
  - **Mitigation:** Use ToTitle function in all templates

- [ ] Type conversions (uuid->string) incorrect
  - **Impact:** Database schema doesn't match model types
  - **Mitigation:** Verify fieldTypeToGoType and fieldTypeToSQL mappings

---

## Next Steps (If Tests Pass)

1. ✅ Semantic edit loop works end-to-end
2. ⏳ Complete Phase 8: Parameterize remaining generators
3. ⏳ Wire up IntentMapper to actual LLM
4. ⏳ Package as production feature
5. ⏳ User documentation

---

## Conclusion

This real-world test validates that:
- User edits are truly preserved
- Semantic changes apply correctly
- Code quality remains high
- Git workflow is clean
- No data loss occurs

If all checks pass, the semantic edit loop is ready for production use.
