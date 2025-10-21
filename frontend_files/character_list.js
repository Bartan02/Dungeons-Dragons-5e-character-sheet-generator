const listContainer = document.getElementById("character-list");

fetch("http://localhost:8080/api/characters")
  .then(res => res.json())
  .then(names => {
    names.forEach(name => {
      const li = document.createElement("li");
      li.style = "cursor: pointer";
      const a = document.createElement("a");
      a.onclick = () => {loadCharacter(name)}
      a.textContent = name;
      li.appendChild(a);
      listContainer.appendChild(li);
    });
  })
  .catch(err => console.error("Failed to load characters:", err));