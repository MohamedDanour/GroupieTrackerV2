const minc = document.querySelector("#minCreation")
const maxc = document.querySelector("#maxCreation")

const mina = document.querySelector("#minAlbum")
const maxa = document.querySelector("#maxAlbum")

console.log(mina)
console.log(maxa)

function CheckOther(relevant, other, ismin) {
    const current_val = relevant.value
    const other_val = other.value

    if (other_val === "" || current_val === "") {
        return
    }

    if (
        (ismin && Number(current_val) > Number(other_val)) ||
        (!ismin && Number(current_val) < Number(other_val))
    ) {
        other.value = ""
    }
}

minc.addEventListener("change", () => {
    CheckOther(minc, maxc, true)
})
maxc.addEventListener("change", () => {
    CheckOther(maxc, minc, false)
})


mina.addEventListener("change", () => {
    CheckOther(mina, maxa, true)
})

maxa.addEventListener("change", () =>  {
    CheckOther(maxa, mina, false)
})










/*
minc.addEventListener("change", () => {
    const min_sel = minc.value

    for (const option of maxc.options) {
        if (min_sel === "") {
            option.hidden = false
            continue
        }
        if (option.value === "") {
            continue
        }
    
        if (option.value < min_sel) {
            option.hidden = true
        } else {
            option.hidden = false
        }
    }
})*/