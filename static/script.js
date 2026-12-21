const minc = document.querySelector("#minCreation")
const maxc = document.querySelector("#maxCreation")

const mina = document.querySelector("#minAlbum")
const maxa = document.querySelector("#maxAlbum")

function CheckOther(relevant, other, ismin) {
    const current_val = relevant.value
    const other_val = other.value

    if (other_val === "" || current_val === "") {
        return
    }

    if (
        (ismin && current_val > other_val) ||
        (!ismin && current_val < other_val)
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