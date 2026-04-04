const response = {
  question: "Sure.",
  yell: "Whoa, chill out!",
  combo: "Calm down, I know what I'm doing!",
  silence: "Fine. Be that way!",
  default: 'Whatever.'
} as const;

export function hey(message: string): typeof response[keyof typeof response] {
  const isQuestion = message.trim().match(/\?$/);
  const isYelling = !message.match(/[a-z]/) && message.match(/[A-Z]/)?.length !== undefined;
  const isSilence = message.length == 0 || message.trim().length === 0;

  if (isSilence) {
    return response.silence;
  }
  if (isYelling) {
    if (isQuestion) {
      return response.combo;
    }
    return response.yell;
  }
  if (isQuestion) {
    return response.question;
  }

  return response.default;
}
