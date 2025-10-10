package util

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestHashPassword(t *testing.T){
	testPassword := "mytestpassword"
	hashed, err := HashPassword(testPassword);if err != nil {
		fmt.Println(err)
		t.Errorf("Test Failed: HashPassword failed")
		return
	}
	if hashed == testPassword{
		t.Errorf("Test Failed: Password was not hashed")
		return
	}
	cases := []struct{
		test string
		expect bool
	}{
		{
			test: testPassword,
			expect: true,
		},
		{
			test: "wrongpass",
			expect: false,
		},
	}
	for _, c := range cases{

	ok, err := ComparePassword(c.test, hashed); if err != nil {
		fmt.Println(err)
		t.Errorf("Test Failed: Compare password failed")
		return
	}
	if ok != c.expect {
		t.Errorf("Test Failed: failed for entry %s", c.test)
	}

	}
	
	fmt.Println("Test Passed")
}


func TestMakeJWT(t *testing.T){
	testId := uuid.New()
	token, err := CreateJWT(testId.String(), 0); if err != nil{
		fmt.Println(err)
		t.Errorf("CreateJWT failed with error: Test Failed")
		return
	}
	fmt.Println("JWT Generated:", token, "Test passed")
}

func TestVerifyJWT(t *testing.T){
	testId := uuid.New()
	token, err := CreateJWT(testId.String(), 0); if err != nil {
		t.Errorf("Test Failed: token generation failed")
		return
	}
	payload, err := VerifyJWT(token); if err != nil{
		fmt.Println(err)
		t.Errorf("Test failed: payload verification failed")
		return
	}
	fmt.Println("tk:", payload)
	if payload != testId.String() {
		t.Errorf("Token verify failed: response mismatch %s -> %s", testId, payload)
		return
	}
	fmt.Println("Test Passed")
}