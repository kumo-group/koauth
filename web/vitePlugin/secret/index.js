export function AddSecret(...secrets) {
  if (!secrets || secrets.length < 2) {
    secrets = ['','']
  }
  global['kma-project-name'] = secrets[0]
  global['kma-secret'] = secrets[1]
}
