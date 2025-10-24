const tabs = document.querySelectorAll('.tab');
const contents = document.querySelectorAll('.tab-content');

tabs.forEach(tab => {
  tab.addEventListener('click', () => {
    tabs.forEach(t => t.classList.remove('active'));
    contents.forEach(c => c.classList.remove('active'));
    tab.classList.add('active');
    document.getElementById(tab.dataset.tab).classList.add('active');
  });
});

const uploadForm = document.getElementById('uploadForm');
const fileInput = document.getElementById('fileInput');
const uploadStatus = document.getElementById('uploadStatus');
const gallery = document.getElementById('imageGallery');

// Função para carregar imagens do backend
async function fetchImages() {
  try {
    const response = await fetch("http://localhost:8080/images");
    if (!response.ok) throw new Error("Erro ao buscar imagens");
    const urls = await response.json(); // ["url1", "url2", ...]
    updateGallery(urls);
  } catch (err) {
    console.error(err);
  }
}

// Atualiza a galeria
function updateGallery(urls) {
  gallery.innerHTML = "";
  urls.forEach(src => {
    const img = document.createElement('img');
    img.src = src;
    gallery.appendChild(img);
  });
}

// Evento de envio de formulário
uploadForm.addEventListener('submit', async (e) => {
  e.preventDefault();
  const file = fileInput.files[0];
  if (!file) return;

  const formData = new FormData();
  formData.append('file', file);

  try {
    const response = await fetch("http://localhost:8080/upload", {
      method: "POST",
      body: formData
    });
    if (!response.ok) throw new Error("Erro ao enviar imagem");

    const result = await response.json(); // { "url": "..." }
    const uploadedUrl = result.url;

    uploadStatus.textContent = "Imagem enviada com sucesso!";
    fileInput.value = "";

    // Adiciona a imagem recém enviada à galeria
    fetchImages();
  } catch (err) {
    console.error(err);
    uploadStatus.textContent = "Falha ao enviar a imagem.";
  }
});

// Carrega imagens ao iniciar
fetchImages();

