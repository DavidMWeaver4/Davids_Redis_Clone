package persistence

func (a *AOF) StartRewriteBuffer() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.file == nil {
		return ErrAOFClosed
	}
	if a.rewriteActive {
		return ErrRewriteActive
	}

	a.rewriteBuffer = nil
	a.rewriteActive = true
	a.rewriteRunning = false
	return nil
}

/*
func (a *AOF) abortRewriteBuffer() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.rewriteBuffer = nil
	a.rewriteActive = false
	a.rewriteRunning = false
}

func (a *AOF) bufferCommand(command protocol.Value) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.rewriteActive {
		return
	}

	a.rewriteBuffer = append(a.rewriteBuffer, command)
}

/*
func (a *AOF) stopRewriteBuffer() []protocol.Value {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.rewriteActive = false
	buffer := a.rewriteBuffer
	a.rewriteBuffer = nil
	return buffer
}
*/
