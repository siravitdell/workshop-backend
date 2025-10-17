# KBTG Backend API - Pull Request Template

## 📋 Description
<!-- Provide a brief description of the changes -->

## 🔄 Type of Change
<!-- Mark with an `x` all that apply -->

- [ ] 🐛 Bug fix (non-breaking change which fixes an issue)
- [ ] ✨ New feature (non-breaking change which adds functionality)
- [ ] 💥 Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] 📚 Documentation update
- [ ] 🔧 Refactoring (no functional changes)
- [ ] ⚡ Performance improvement
- [ ] 🧪 Test coverage improvement
- [ ] 🎨 Code style/formatting changes

## 🎯 Related Issues
<!-- Link to related issues using # -->
Fixes #(issue number)
Closes #(issue number)

## 🧪 Testing
<!-- Describe the tests you ran and how to reproduce them -->

### Test Cases
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manual testing completed
- [ ] Performance impact assessed

### Testing Instructions
```bash
# Commands to test the changes
make test
make test-integration
```

## 📸 Screenshots
<!-- If applicable, add screenshots to help explain your changes -->

## ✅ Checklist
<!-- Mark with an `x` all that apply -->

### Code Quality
- [ ] My code follows the KBTG coding standards
- [ ] I have performed a self-review of my code
- [ ] I have commented my code, particularly in hard-to-understand areas
- [ ] I have made corresponding changes to the documentation
- [ ] My changes generate no new warnings
- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes

### Security
- [ ] I have checked for security vulnerabilities
- [ ] No sensitive information is exposed in logs or code
- [ ] Input validation is properly implemented
- [ ] Authentication and authorization are properly handled

### Database
- [ ] Database migrations are included (if applicable)
- [ ] Database changes are backward compatible
- [ ] Proper indexes are added for new queries

### API Changes
- [ ] API documentation is updated (result.yaml)
- [ ] Breaking changes are documented
- [ ] Versioning strategy is followed

### Performance
- [ ] Performance impact has been considered
- [ ] Database queries are optimized
- [ ] Memory usage is reasonable
- [ ] Response times are acceptable

## 🚀 Deployment Notes
<!-- Any special instructions for deployment -->

### Configuration Changes
<!-- List any new environment variables or configuration changes -->

### Database Changes
<!-- List any database migrations or schema changes -->

### Infrastructure Changes
<!-- List any infrastructure or deployment changes needed -->

## 📝 Additional Notes
<!-- Any additional information that would be helpful for reviewers -->

---

## 👀 Reviewer Guidelines

### Focus Areas
- [ ] Code correctness and logic
- [ ] Performance implications
- [ ] Security considerations
- [ ] Test coverage
- [ ] Documentation completeness
- [ ] API design consistency
- [ ] Error handling
- [ ] Code maintainability

### Review Commands
```bash
# Checkout and test the PR
git checkout feature-branch
make dev
make test
make lint
```

### Acceptance Criteria
- [ ] All CI checks pass
- [ ] Code coverage meets threshold (>80%)
- [ ] No security vulnerabilities introduced
- [ ] Documentation is complete and accurate
- [ ] Changes align with architectural principles