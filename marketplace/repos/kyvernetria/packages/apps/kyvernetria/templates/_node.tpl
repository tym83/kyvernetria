{{- /*
One node: a virtual machine that boots plain Ubuntu, takes the scripts and its
Secret from two small disks and installs the Kyvernetria release itself.
Arguments: root, role (control-plane or worker), name, size.
*/ -}}
{{- define "kyvernetria.node" -}}
{{- $v := .root.Values }}
{{- $cpu := .size.cpuLimit | default (toString .size.cores) }}
apiVersion: kubevirt.io/v1
kind: VirtualMachine
metadata:
  name: {{ .name }}
  labels:
    {{- include "kyvernetria.labels" .root | nindent 4 }}
    kyvernetria.io/role: {{ .role }}
spec:
  runStrategy: Always
  {{- if $v.storageClass }}
  dataVolumeTemplates:
    - metadata:
        name: {{ .name }}
      spec:
        source:
          registry:
            url: {{ printf "docker://%s" $v.nodeImage | quote }}
        storage:
          storageClassName: {{ $v.storageClass | quote }}
          resources:
            requests:
              storage: {{ $v.diskSize }}
  {{- end }}
  template:
    metadata:
      labels:
        app.kubernetes.io/name: kyvernetria
        app.kubernetes.io/instance: {{ .root.Release.Name }}
        kyvernetria.io/role: {{ .role }}
    spec:
      hostname: {{ .name }}
      subdomain: {{ .root.Release.Name }}-nodes
      evictionStrategy: None
      terminationGracePeriodSeconds: 60
      affinity:
        podAntiAffinity:
          preferredDuringSchedulingIgnoredDuringExecution:
            - weight: 100
              podAffinityTerm:
                topologyKey: kubernetes.io/hostname
                labelSelector:
                  matchLabels:
                    app.kubernetes.io/instance: {{ .root.Release.Name }}
                    kyvernetria.io/role: {{ .role }}
      domain:
        cpu:
          cores: {{ .size.cores }}
        memory:
          guest: {{ .size.memory }}
        resources:
          requests:
            cpu: {{ mul 50 .size.cores }}m
            memory: {{ .size.memoryRequest | default .size.memory }}
          limits:
            cpu: {{ $cpu | quote }}
            memory: {{ .size.memory }}
        devices:
          disks:
            - { name: root, disk: { bus: virtio } }
            {{- if not $v.storageClass }}
            - { name: data, serial: kyvdata, disk: { bus: virtio } }
            {{- end }}
            - { name: cloudinit, disk: { bus: virtio } }
            - { name: scripts, disk: { bus: virtio } }
            - { name: identity, disk: { bus: virtio } }
          # The node's address has to be the pod's: etcd and the kube-apiservers
          # find each other by it.
          interfaces:
            - { name: default, bridge: {} }
      networks:
        - { name: default, pod: {} }
      {{- if eq .role "control-plane" }}
      readinessProbe:
        httpGet: { path: /readyz, port: 6443, scheme: HTTPS }
        initialDelaySeconds: 60
        periodSeconds: 10
        timeoutSeconds: 5
      {{- end }}
      volumes:
        {{- if $v.storageClass }}
        - name: root
          dataVolume: { name: {{ .name }} }
        {{- else }}
        - name: root
          containerDisk: { image: {{ $v.nodeImage | quote }} }
        - name: data
          emptyDisk: { capacity: {{ $v.diskSize }} }
        {{- end }}
        - name: scripts
          configMap: { name: {{ .root.Release.Name }}-scripts, volumeLabel: kyvscripts }
        - name: identity
          secret: { secretName: {{ .root.Release.Name }}-{{ .role }}, volumeLabel: kyvidentity }
        - name: cloudinit
          cloudInitNoCloud:
            secretRef: { name: {{ .root.Release.Name }}-cloud-init }
{{- end }}
