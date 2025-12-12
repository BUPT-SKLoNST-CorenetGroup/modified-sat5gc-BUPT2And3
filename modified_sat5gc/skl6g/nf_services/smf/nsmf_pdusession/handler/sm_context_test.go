package handler

func TestCreateSMContext(t *testing.T) {
	// Prepare test data
	smContextCreateData := models.SmContextCreateData{
		Supi:          "testSupi",
		PduSessionId:  123,
		SNssai:        "testSNssai",
	}

	// Call the function being tested
	smContext, err := CreateSMContext(smContextCreateData)

	// Check the result
	if err != nil {
		t.Errorf("CreateSMContext returned an error: %v", err)
	}

	expectedSmContextId := "testSupi-123"
	if smContext.SmContextId != expectedSmContextId {
		t.Errorf("CreateSMContext returned incorrect SmContextId, got: %s, want: %s", smContext.SmContextId, expectedSmContextId)
	}

	if smContext.PduSessionId != smContextCreateData.PduSessionId {
		t.Errorf("CreateSMContext returned incorrect PduSessionId, got: %d, want: %d", smContext.PduSessionId, smContextCreateData.PduSessionId)
	}

	if smContext.SNssai != smContextCreateData.SNssai {
		t.Errorf("CreateSMContext returned incorrect SNssai, got: %s, want: %s", smContext.SNssai, smContextCreateData.SNssai)
	}
}