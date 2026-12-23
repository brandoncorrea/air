// Fails if a Stryker run cut short left its mutants in ui/: `make -C ui check` runs it, so
// that a killed run can't reach master by luck. Run from ui/.
import { gitLimit, strykerLeftovers } from './leftovers.ts'

const found = strykerLeftovers('.', gitLimit)
if (found.length > 0) {
  console.error(`A Stryker run left these in ui/; restore them with git checkout -- . and remove its stryker-setup-*.js:\n${found.join('\n')}`)
  process.exit(1)
}
