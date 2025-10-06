
.PHONY: tool
tool/%:
	go tool -modfile=go.tool.mod $*

.PHONY: buf
buf/%:
	$(MAKE) tool/buf $*

.PHONY: proto
proto:
	$(MAKE) buf/generate