package server

import "errors"

func (s *Server) RewriteAOF() error {
	s.writeMu.Lock()

	if s.aof == nil {
		s.writeMu.Unlock()
		return errors.New("AOF is not enabled")
	}
	err := s.aof.StartRewriteBuffer()
	if err != nil {
		s.writeMu.Unlock()
		return err
	}
	snapshot := s.store.Snapshot()
	s.writeMu.Unlock()

	return s.aof.Rewrite(snapshot)
}
