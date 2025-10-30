async function loadCharacter(name) {
  try {
    const response = await fetch(`http://localhost:8080/api/character?name=${name}`);
    const character = await response.json();

    // --- BASIC INFO ---
    document.getElementsByName("charname")[0].value = character.character_name || "";
    document.getElementsByName("classlevel")[0].value = `${character.class.Name || ""} ${character.level.Level || ""}`;
    document.getElementsByName("background")[0].value = character.background || "";
    document.getElementsByName("race")[0].value = character.race.Name || "";

    // --- PROFICIENCY BONUS ---
    const level = character.level.Level || 1;
    const proficiency = getProficiencyBonus(level);
    setValue("proficiencybonus", `+${proficiency}`);

    // --- ABILITY SCORES ---
    const abilities = character.ability_scores || {};
    const modifiers = {};
    for (const [abbr, statName] of Object.entries({
      STR: "Strength",
      DEX: "Dexterity",
      CON: "Constitution",
      INT: "Intelligence",
      WIS: "Wisdom",
      CHA: "Charisma"
    })) {
      const score = abilities[abbr];
      const mod = calcModifier(score);
      modifiers[abbr] = mod;
      setValue(`${statName}score`, score);
      setValue(`${statName}mod`, formatModifier(mod));
    }

    // --- INITIATIVE ---
    setValue("initiative", formatModifier(modifiers.DEX));

    // --- SAVING THROWS ---
    const savingThrows = character.class?.Saving_throws || [];
    for (const [abbr, statName] of Object.entries({
      STR: "Strength",
      DEX: "Dexterity",
      CON: "Constitution",
      INT: "Intelligence",
      WIS: "Wisdom",
      CHA: "Charisma"
    })) {
      const prof = savingThrows.includes(abbr);
      const total = modifiers[abbr] + (prof ? proficiency : 0);
      setValue(`${statName}-save`, formatModifier(total));
      const chk = document.getElementsByName(`${statName}-save-prof`)[0];
      if (chk) chk.checked = prof;
    }

    // --- SKILLS ---
    const skills = character.class?.Skills || [];
    const skillModifiers = {
      "Acrobatics": modifiers.DEX,
      "Animal Handling": modifiers.WIS,
      "Arcana": modifiers.INT,
      "Athletics": modifiers.STR,
      "Deception": modifiers.CHA,
      "History": modifiers.INT,
      "Insight": modifiers.WIS,
      "Intimidation": modifiers.CHA,
      "Investigation": modifiers.INT,
      "Medicine": modifiers.WIS,
      "Nature": modifiers.INT,
      "Perception": modifiers.WIS,
      "Performance": modifiers.CHA,
      "Persuasion": modifiers.CHA,
      "Religion": modifiers.INT,
      "Sleight of Hand": modifiers.DEX,
      "Stealth": modifiers.DEX,
      "Survival": modifiers.WIS
    };

    for (const [skill, baseMod] of Object.entries(skillModifiers)) {
      const prof = skills.some(s => s.toLowerCase() === skill.toLowerCase());
      const total = baseMod + (prof ? proficiency : 0);
      setValue(`${skill}`, formatModifier(total));
      const chk = document.getElementsByName(`${skill}-prof`)[0];
      if (chk) chk.checked = prof;
    }

    // --- PASSIVE PERCEPTION ---
    const perceptionMod = skillModifiers["Perception"];
    const perceptionProf = skills.some(s => s === "Perception");
    const passivePerception = 10 + perceptionMod + (perceptionProf ? proficiency : 0);
    setValue("passiveperception", passivePerception);

    // --- EQUIPMENT (Armor, Shield, Weapons, Misc) ---
    const eq = character.equipment || {};
    const armor = eq.Armor?.name?.toLowerCase() || "";
    const armorClassData = eq.Armor?.armor_class || {};
    const shield = eq.Shield || "";
    const weapons = eq.Weapons
      ? Object.entries(eq.Weapons).map(([slot, weapon]) => `${slot}: ${weapon?.name || ""}`)
      : [];

    const dexMod = modifiers.DEX || 0;
    let armorClass = 10 + dexMod;

    if (armorClassData.base) {
      // If API provided structured armor_class
      if (armorClassData.dex_bonus) {
        armorClass = armorClassData.base + dexMod;
      } else {
        armorClass = armorClassData.base;
      }
    } else {
      let dexCap = dexMod;
      switch (armor) {
        case "leather armor":
        case "padded":
          armorClass = 11 + dexMod;
          break;
        case "studded leather":
          armorClass = 12 + dexMod;
          break;
        case "hide":
          dexCap = Math.min(dexMod, 2);
          armorClass = 12 + dexCap;
          break;
        case "chain shirt":
          dexCap = Math.min(dexMod, 2);
          armorClass = 13 + dexCap;
          break;
        case "scale mail":
          dexCap = Math.min(dexMod, 2);
          armorClass = 14 + dexCap;
          break;
        case "breastplate":
          dexCap = Math.min(dexMod, 2);
          armorClass = 14 + dexCap;
          break;
        case "half plate":
          dexCap = Math.min(dexMod, 2);
          armorClass = 15 + dexCap;
          break;
        case "ring mail":
          armorClass = 14;
          break;
        case "chain mail":
          armorClass = 16;
          break;
        case "splint":
          armorClass = 17;
          break;
        case "plate armor":
          armorClass = 18;
          break;
        default: // Unarmored
          armorClass = 10 + dexMod;
      }
    }

    if (shield && shield.trim() !== "") {
      armorClass += 2;
    }

    document.querySelector("input[name='ac']").value = armorClass;

    const equipmentText = [
      armor ? `Armor: ${armor}` : "",
      shield ? `Shield: ${shield}` : "",
      ...weapons.map(w => `Weapon: ${w}`)
    ]
      .filter(Boolean)
      .join("\n");

    document.querySelector("section.equipment textarea").value =
      equipmentText || "No equipment listed";

    
    // --- EQUIPMENT TABLE (attacks section) ---
    const attackTable = document.querySelector(".attacksandspellcasting table tbody");
    attackTable.innerHTML = "";

    if (eq.Weapons) {
      Object.entries(eq.Weapons).forEach(([slot, weapon], i) => {
        const weaponName = weapon?.name || "";
        const atkBonus = formatModifier((modifiers.STR || 0) + proficiency);
        const row = document.createElement("tr");
        row.innerHTML = `
          <td><input name="atkname${i + 1}" value="${weaponName}" /></td>
          <td><input name="atkbonus${i + 1}" value="${atkBonus}" /></td>
          <td><input name="atkdamage${i + 1}" value="1d8 slashing" /></td>
        `;
        attackTable.appendChild(row);
      });
    }

    // --- SPELLS SECTION ---
    const spellSlots = character.spell_slots || {};
    let spellText = "";

    if (Object.keys(spellSlots).length > 0) {
      for (const [level, count] of Object.entries(spellSlots)) {
        spellText += `Level ${level}: ${count} slots\n`;
      }
    } else {
      spellText = "No spells available";
    }

    document.querySelector(".attacksandspellcasting textarea").value = spellText.trim();

    // --- HIT POINTS ---
    document.getElementsByName("currenthp")[0].value = character.hit_points || "";
  } catch (err) {
    console.error("Failed to load character:", err);
  }
}

// --- Helper Functions ---
function setValue(fieldName, val) {
  const el = document.getElementsByName(fieldName)[0];
  if (el) el.value = val ?? "";
}

function calcModifier(score) {
  if (!score) return 0;
  return Math.floor((score - 10) / 2);
}

function formatModifier(mod) {
  return mod >= 0 ? `+${mod}` : `${mod}`;
}

function getProficiencyBonus(level) {
  if (level <= 4) return 2;
  if (level <= 8) return 3;
  if (level <= 12) return 4;
  if (level <= 16) return 5;
  return 6;
}