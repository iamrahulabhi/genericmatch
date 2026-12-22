import pytest

from parse_nppa import extract_rows


HEADER = ["Sl. No.", "Medicines", "Dosage form and strength", "Unit", "Ceiling\nprice (in Rs.)"]


def test_extracts_english_tables_and_integer_paise():
    entries = extract_rows([
        [["1", "Ignored earlier table", "Tablet 650mg", "1 Tablet", "2.05"]],
        [HEADER, ["1", "Paracetamol", "Tablet\n650mg", "1 Tablet", "2.05"]],
        [HEADER, ["2", "Tramadol", "Capsule 50mg", "1 Capsule", "4.93"]],
    ])
    assert entries == [
        dict(formulation="Paracetamol", strength="Tablet 650mg", unit="1 Tablet", ceiling_price_paise=205),
        dict(formulation="Tramadol", strength="Capsule 50mg", unit="1 Capsule", ceiling_price_paise=493),
    ]


@pytest.mark.parametrize(("row", "error"), [
    (["2", "Paracetamol", "Tablet 650mg", "1 Tablet", "2.05"], "row number"),
    (["1", "Paracetamol", "Tablet 650mg", "1 Tablet", "2.051"], "invalid"),
    (["1", "Paracetamol", "Tablet 650mg", "", "2.05"], "invalid"),
    (["1", "Paracetamol", "Tablet 650mg", "1 Tablet", "0"], "Non-positive"),
])
def test_rejects_incomplete_or_ambiguous_extraction(row, error):
    with pytest.raises(ValueError, match=error):
        extract_rows([[HEADER, row]])
