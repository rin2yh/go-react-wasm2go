const directive = /^\s*oxlint-(disable|enable)/;
const reason = /^\s*oxlint-enable|\s--\s+\S/;

export const nocomment = {
  meta: { type: "suggestion" },
  create: (context) => ({
    Program() {
      for (const comment of context.sourceCode.getAllComments()) {
        if (comment.type === "Shebang") continue;
        if (!directive.test(comment.value)) context.report({ loc: comment.loc, message: "do not write comments. Record decisions in docs/adr" });
        else if (!reason.test(comment.value)) context.report({ loc: comment.loc, message: "write the reason for disabling the linter after --" });
      }
    },
  }),
};
