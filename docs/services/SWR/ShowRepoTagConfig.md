# ShowRepoTagConfig

获取镜像的Config信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/tags/{{tag}}/config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    **参数解释**：
    组织名称。用于唯一标识一个组织，组织下的所有镜像仓库都属于该组织。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，不同类型分隔符不能直接相连），小写字母或数字结尾，长度1~64个字符。
    
    **默认取值**：
    不涉及。
  --repository
    required    string    path    **参数解释**：
    镜像仓库名称过滤关键字，用于模糊匹配镜像仓库列表。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    小写字母或数字开头，后面跟小写字母、数字、小数点、斜杠、下划线或中划线（其中下划线最多允许连续两个，不同类型分隔符不能直接相连），小写字母或数字结尾，长度1~128个字符。
    
    **默认取值**：
    不涉及。
  --tag
    required    string    path    **参数解释**：
    镜像版本名称。用于唯一标识镜像仓库下的一个镜像版本。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    小写字母或数字开头，后面跟小写字母、数字、小数点、斜杠、下划线或中划线（其中下划线最多允许连续两个，不同类型分隔符不能直接相连），小写字母或数字结尾，长度1~128个字符。
    
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud SWR ShowRepoTagConfig --cli-profile=profileName --namespace=value --repository=value --tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"architecture\": \"amd64\",\n  \"config\": {\n    \"Hostname\": \"\",\n    \"Domainname\": \"\",\n    \"User\": \"\",\n    \"AttachStdin\": false,\n    \"AttachStdout\": false,\n    \"AttachStderr\": false,\n    \"Tty\": false,\n    \"OpenStdin\": false,\n    \"StdinOnce\": false,\n    \"Env\": [\n      \"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\"\n    ],\n    \"Cmd\": null,\n    \"Image\": \"sha256:46707487451662e1e73783dbc15652f47aa970d670097c3ba5d3a8b258217695\",\n    \"Volumes\": null,\n    \"WorkingDir\": \"\",\n    \"Entrypoint\": null,\n    \"OnBuild\": null,\n    \"Labels\": null\n  },\n  \"container\": \"8d7f5bb14f04a5133af46d3b5386eb22db0d2ac6759ca14a29da78ce6de51131\",\n  \"container_config\": {\n    \"Hostname\": \"8d7f5bb14f04\",\n    \"Domainname\": \"\",\n    \"User\": \"\",\n    \"AttachStdin\": false,\n    \"AttachStdout\": false,\n    \"AttachStderr\": false,\n    \"Tty\": false,\n    \"OpenStdin\": false,\n    \"StdinOnce\": false,\n    \"Env\": [\n      \"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\"\n    ],\n    \"Cmd\": [\n      \"/bin/sh\",\n      \"-c\",\n      \"#(nop) ADD file:b21f345b5228b34cf0cf1840b6ad34f82ef8a67dcca48579cb4e850b61210ac2 in ./ \"\n    ],\n    \"Image\": \"sha256:46707487451662e1e73783dbc15652f47aa970d670097c3ba5d3a8b258217695\",\n    \"Volumes\": null,\n    \"WorkingDir\": \"\",\n    \"Entrypoint\": null,\n    \"OnBuild\": null,\n    \"Labels\": {\n    }\n  },\n  \"created\": \"2026-06-15T11:34:56.576176011Z\",\n  \"docker_version\": \"17.06.1-ce-rc1\",\n  \"history\": [\n    {\n      \"created\": \"2026-06-15T11:34:51.570414484Z\",\n      \"created_by\": \"/bin/sh -c #(nop) ADD file:390bb274680b554bff52c464573e152bb99affac2dcf15a7db920e3a19120911 in ./ \"\n    },\n    {\n      \"created\": \"2026-06-15T11:34:54.400891407Z\",\n      \"created_by\": \"/bin/sh -c #(nop) ADD file:b35aec1b4701f41f8e34c937f9a7e183789697154484a859d0c2fd5ff6421e41 in ./ \"\n    },\n    {\n      \"created\": \"2026-06-15T11:34:56.576176011Z\",\n      \"created_by\": \"/bin/sh -c #(nop) ADD file:b21f345b5228b34cf0cf1840b6ad34f82ef8a67dcca48579cb4e850b61210ac2 in ./ \"\n    }\n  ],\n  \"os\": \"linux\",\n  \"rootfs\": {\n    \"type\": \"layers\",\n    \"diff_ids\": [\n      \"sha256:19492fcceac65df11eb6cf171166925eae8ff69a398c4056fba48af07d4dff97\",\n      \"sha256:cb9e8787a9bbdaf932cff30cacdc8d14f297b9dab22dd2cc96f2401540048bb9\",\n      \"sha256:0654966eb0203f59f34b66d77b99bedfa8c87094532ce4e6d0ece3ac317dfaf3\"\n    ]\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
