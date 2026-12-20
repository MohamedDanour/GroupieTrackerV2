const minc = document.querySelector("#minCreation")
const maxc = document.querySelector("#maxCreation")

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