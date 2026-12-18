# Gufo extensions in the stack

**Code:** MG-009
**Status:** Draft

## Story

As the stack's owner, I want the stack to list the Gufo extensions its models need, so that
`pull` installs them along with their models.

## Notes

- Today you install extensions by hand (`gufo extension install <name>`, from the registry at
  gufo-org/gufo-extension). multi-gufo mounts the extensions volume into every container so
  their models serve.
- Proposed: `gufo.extensions: [lfm3]`. `pull` installs the missing ones before the models, and
  after an image change runs `gufo extension update`, since a module matches one Gufo build.
- Find out on the machine whether installing an extension twice fails, whether it needs the
  GPU (it loads the module to check it), and how it asks for confirmation. That decides whether
  `pull` needs a terminal for it.
