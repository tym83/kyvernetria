//go:build js

/*
Copyright 2026 The Kyvernetria Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"syscall/js"
)

// main offers kyvernetriaCluster(request) to the page: JSON in, JSON out, or
// an Error.
func main() {
	labs := newLabs()
	js.Global().Set("kyvernetriaCluster", js.FuncOf(func(_ js.Value, args []js.Value) any {
		answer, err := labs.answer(args[0].String())
		if err != nil {
			return js.Global().Get("Error").New(err.Error())
		}
		return answer
	}))
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("kyvernetria-cluster-ready"))
	select {}
}
