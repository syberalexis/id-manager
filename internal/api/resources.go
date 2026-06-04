package api

import "net/http"

func (s *Server) generate(w http.ResponseWriter, r *http.Request) error {
	var req GenerateRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	spec, err := req.toSpec()
	if err != nil {
		return err
	}
	created, err := s.identifiers.Generate(spec, req.association())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, identifierResponse(created))
	return nil
}

func (s *Server) addIdentifier(w http.ResponseWriter, r *http.Request) error {
	var req CreateRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	value, err := req.validatedValue()
	if err != nil {
		return err
	}
	created, err := s.identifiers.Add(value, req.Type, req.association())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, identifierResponse(created))
	return nil
}

func (s *Server) listIdentifiers(w http.ResponseWriter, _ *http.Request) error {
	items, err := s.identifiers.List()
	if err != nil {
		return err
	}
	out := make([]IdentifierResponse, 0, len(items))
	for i := range items {
		out = append(out, identifierResponse(&items[i]))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) getIdentifier(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	found, err := s.identifiers.Get(id)
	if err != nil {
		return err
	}
	if found == nil {
		return notFound("identifier", id)
	}
	writeJSON(w, http.StatusOK, identifierResponse(found))
	return nil
}

func (s *Server) deleteIdentifier(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	deleted, err := s.identifiers.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return notFound("identifier", id)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) listBlocklist(w http.ResponseWriter, _ *http.Request) error {
	items, err := s.blocklist.List()
	if err != nil {
		return err
	}
	out := make([]BlockedPatternResponse, 0, len(items))
	for i := range items {
		out = append(out, blockedPatternResponse(&items[i]))
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func (s *Server) addBlocklist(w http.ResponseWriter, r *http.Request) error {
	var req CreateBlockedPatternRequest
	if err := decode(r, &req); err != nil {
		return err
	}
	pattern, err := req.validatedPattern()
	if err != nil {
		return err
	}
	created, err := s.blocklist.Add(pattern)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, blockedPatternResponse(created))
	return nil
}

func (s *Server) deleteBlocklist(w http.ResponseWriter, r *http.Request) error {
	id, err := parseID(r)
	if err != nil {
		return err
	}
	deleted, err := s.blocklist.Remove(id)
	if err != nil {
		return err
	}
	if !deleted {
		return notFound("blocked pattern", id)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
