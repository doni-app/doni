package kafka

import "google.golang.org/protobuf/proto"

// typeOf é o ce_type de um evento: o nome completo da mensagem no .proto.
// Tirado do próprio tipo gerado, para um erro de digitação não passar.
func typeOf(m proto.Message) string {
	return string(m.ProtoReflect().Descriptor().FullName())
}
