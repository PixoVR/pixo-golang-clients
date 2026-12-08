package allocator

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"

	abstractClient "github.com/PixoVR/pixo-golang-clients/pixo-platform/abstract"
	"github.com/PixoVR/pixo-golang-clients/pixo-platform/urlfinder"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Build workflows", func() {

	var (
		status      int
		body        string
		lastRequest *http.Request
		client      *Client
	)

	BeforeEach(func() {
		status = http.StatusOK
		body = ""
		lastRequest = nil

		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			lastRequest = r
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		})
		server := httptest.NewServer(handler)
		DeferCleanup(server.Close)

		serverURL, err := url.Parse(server.URL)
		Expect(err).NotTo(HaveOccurred())
		port, err := strconv.Atoi(serverURL.Port())
		Expect(err).NotTo(HaveOccurred())

		serviceConfig := urlfinder.ServiceConfig{Service: "allocator", Lifecycle: "local", Port: port}
		abstractConfig := abstractClient.Config{ServiceConfig: serviceConfig, Token: "secret-key"}
		client = &Client{ServiceClient: *abstractClient.NewClient(abstractConfig)}
	})

	Describe("GetBuildWorkflows", func() {

		It("returns each workflow's module ID, and none when the allocator omits it", func() {
			body = `{"message":"success","workflows":[
				{"name":"with-module","status":"Running","createdAt":"2026-11-21T00:00:00Z","moduleId":42},
				{"name":"no-module","status":"Running","createdAt":"2026-11-21T00:00:00Z"}
			]}`

			workflows, err := client.GetBuildWorkflows()

			Expect(err).NotTo(HaveOccurred())
			Expect(workflows).To(HaveLen(2))
			Expect(workflows[0].ModuleID).To(HaveValue(Equal(42)))
			Expect(workflows[1].ModuleID).To(BeNil())
		})
	})

	Describe("StreamBuildWorkflowLogs", func() {

		It("requests the workflow's logs with the token as a bearer token", func() {
			logs, err := client.StreamBuildWorkflowLogs(context.Background(), "build-abc")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(logs.Close)

			Expect(lastRequest.Method).To(Equal(http.MethodGet))
			Expect(lastRequest.URL.Path).To(Equal("/allocator/build/workflows/build-abc/logs"))
			Expect(lastRequest.Header.Get("Authorization")).To(Equal("Bearer secret-key"))
		})

		It("returns the raw event stream, framing included", func() {
			body = "event:message\ndata:{\"step\":\"build\",\"lines\":\"hello\"}\n\n"

			logs, err := client.StreamBuildWorkflowLogs(context.Background(), "build-abc")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(logs.Close)

			streamed, err := io.ReadAll(logs)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(streamed)).To(Equal(body))
		})

		It("returns an error when the allocator does not return the logs", func() {
			status = http.StatusInternalServerError

			logs, err := client.StreamBuildWorkflowLogs(context.Background(), "build-abc")

			Expect(err).To(HaveOccurred())
			Expect(logs).To(BeNil())
		})
	})
})
