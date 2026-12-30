const directive = /^\s*oxlint-(disable|enable)/;
const reason = /^\s*oxlint-enable|\s--\s+\S/;

export const nocomment = {
  meta: { type: "suggestion" },
  create: (context) => ({
    Program() {
      for (const comment of context.sourceCode.getAllComments()) {
        if (comment.type === "Shebang") continue;
        if (!directive.test(comment.value)) context.report({ loc: comment.loc, message: "コメントは書かず、判断は docs/adr に残す" });
        else if (!reason.test(comment.value)) context.report({ loc: comment.loc, message: "リンターを止める理由を、-- のあとに書く" });
      }
    },
  }),
};
