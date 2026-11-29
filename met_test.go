package common

import (
	"fmt"
)

func ExampleCounter() {
	// Initialize ALL needed counters.
	var (
		totalPDUs,
		requestPDUs,
		responsePDUs,
		addRequest,
		addResponse,
		modifyRequest,
		modifyResponse,
		bindRequest,
		unbindRequest,
		bindResponse *Counter
	)

	// Setup our counter "hierarchy" like so:
	//
	//              TOTAL
	//            /       \
	//       REQUESTS   RESPONSES
	//          |           |
	//   <ADD,MOD,...> <ADD,MOD,...>
	//
	// We want ANY PDU -- whether a Request or Response --
	// to ALWAYS increment the appropriate superior counter.
	totalPDUs = new(Counter)
	totalPDUs.SetName([]byte(`totalPDUs`))

	requestPDUs = totalPDUs.Subordinate([]byte(`requestPDUs`))
	addRequest = requestPDUs.Subordinate([]byte(`addRequestPDUs`))
	modifyRequest = requestPDUs.Subordinate([]byte(`modifyRequestPDUs`))
	bindRequest = requestPDUs.Subordinate([]byte(`bindRequestPDUs`))
	unbindRequest = requestPDUs.Subordinate([]byte(`unbindRequestPDUs`))

	responsePDUs = totalPDUs.Subordinate([]byte(`responsePDUs`))
	addResponse = responsePDUs.Subordinate([]byte(`addResponsePDUs`))
	bindResponse = responsePDUs.Subordinate([]byte(`bindResponsePDUs`))
	modifyResponse = responsePDUs.Subordinate([]byte(`modifyResponsePDUs`))

	// Setup is complete. Begin incrementing our type-specific
	// counters. In real life, this would be driven by routine
	// activity on the DSA.
	bindRequest.Increment()
	bindResponse.Increment()
	addRequest.Increment()
	addResponse.Increment()
	modifyRequest.Increment()
	modifyResponse.Increment()
	unbindRequest.Increment()

	fmt.Printf("Total/Req/Resp: %d/%d/%d",
		totalPDUs.Count(),
		requestPDUs.Count(),
		responsePDUs.Count())
	// Output:
	// Total/Req/Resp: 7/4/3
}
