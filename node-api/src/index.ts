import app from "./server";

const PORT = process.env.PORT || 3001;

app.listen(PORT, () => {
  console.log(`Node.js API ejecutándose en el puerto ${PORT}`);
});
