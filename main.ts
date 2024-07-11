import { ChatVertexAI } from "https://esm.sh/@langchain/google-vertexai@0.0.19";
import { HumanMessage } from "https://esm.sh/@langchain/schema";

const model = new ChatVertexAI({
  model: "gemini-1.5-pro",
  temperature: 0
});

async function main(): Promise<void> {
  await model.invoke([new HumanMessage({ content: "Hi! I'm Bob" })]);
}

main();
