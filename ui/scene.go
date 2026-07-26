package ui

import (
	"accounts/services"

	tea "charm.land/bubbletea/v2"
)

type Scene interface {
	tea.Model
	Text() string
	WithServices(services *services.Services) Scene
}

type SceneStack struct {
	// Stack of scenes
	Tail []Scene
	// Current scene
	Head Scene
}

func NewSceneStackFromScene(scene Scene) SceneStack {
	return SceneStack{
		Tail: []Scene{},
		Head: scene,
	}
}

func (s *SceneStack) Push(scene Scene) {
	s.Tail = append(s.Tail, s.Head)
	s.Head = scene
}

func (s *SceneStack) Pop() Scene {
	if len(s.Tail) == 0 {
		return nil
	}
	oldHead := s.Head
	s.Head = s.Tail[len(s.Tail)-1]
	s.Tail = s.Tail[:len(s.Tail)-1]
	return oldHead
}

func (s *SceneStack) Bread() []string {
	// Collect Text() calls to a list
	var texts []string
	for _, scene := range s.Tail {
		texts = append(texts, scene.Text())
	}
	if s.Head != nil {
		texts = append(texts, s.Head.Text())
	}
	return texts
}

type ChangeSceneMsg struct {
	Scene Scene
}

func NewChangeSceneMsg(scene Scene) tea.Msg {
	return ChangeSceneMsg{
		Scene: scene,
	}
}

type PopSceneStackMsg struct{}

func NewPopSceneStackMsg() tea.Msg {
	return PopSceneStackMsg{}
}
