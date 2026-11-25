# ShowRepoTagConfig

Obtain image config information

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/tags/{{tag}}/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    **Parameter description**: Organization name, which uniquely identifies an organization. All image repositories in the organization belong to it.
    
    **Constraints**: None.
    
    **Value range**: starts with a lowercase letter, followed by lowercase letters, digits, periods, underscores, or hyphens (a maximum of two consecutive underscores are allowed, and different types of separators cannot be directly connected), and ends with a lowercase letter or digit. Length: 1 to 64 characters.
    
    **Default value**: None.
  --repository
    required    string    path    **Parameter description**: Fuzzy search keyword of the image repository name, used to fuzzily match the image repository list. 
    
    **Constraints**: None.
    
    **Value range**: starts with a lowercase letter or digit, followed by lowercase letters, digits, periods, slashes, underscores, or hyphens (a maximum of two consecutive underscores are allowed, and different types of separators cannot be directly connected), and ends with a lowercase letter or digit. Length: 1 to 128 characters.
    
    **Default value**: None.
  --tag
    required    string    path    **Parameter description**: Image version name, which uniquely identifies an image version in an image repository.
    
    **Constraints**: None.
    
    **Value range**: starts with a lowercase letter or digit, followed by lowercase letters, digits, periods, slashes, underscores, or hyphens (a maximum of two consecutive underscores are allowed, and different types of separators cannot be directly connected), and ends with a lowercase letter or digit. Length: 1 to 128 characters.
    
    **Default value**: None.
```

## Examples

```bash
hcloud SWR ShowRepoTagConfig --cli-profile=profileName --namespace=value --repository=value --tag=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"architecture\": \"amd64\",\n  \"config\": {\n    \"Hostname\": \"\",\n    \"Domainname\": \"\",\n    \"User\": \"\",\n    \"AttachStdin\": false,\n    \"AttachStdout\": false,\n    \"AttachStderr\": false,\n    \"Tty\": false,\n    \"OpenStdin\": false,\n    \"StdinOnce\": false,\n    \"Env\": [\n      \"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\"\n    ],\n    \"Cmd\": null,\n    \"Image\": \"sha256:46707487451662e1e73783dbc15652f47aa970d670097c3ba5d3a8b258217695\",\n    \"Volumes\": null,\n    \"WorkingDir\": \"\",\n    \"Entrypoint\": null,\n    \"OnBuild\": null,\n    \"Labels\": null\n  },\n  \"container\": \"8d7f5bb14f04a5133af46d3b5386eb22db0d2ac6759ca14a29da78ce6de51131\",\n  \"container_config\": {\n    \"Hostname\": \"8d7f5bb14f04\",\n    \"Domainname\": \"\",\n    \"User\": \"\",\n    \"AttachStdin\": false,\n    \"AttachStdout\": false,\n    \"AttachStderr\": false,\n    \"Tty\": false,\n    \"OpenStdin\": false,\n    \"StdinOnce\": false,\n    \"Env\": [\n      \"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\"\n    ],\n    \"Cmd\": [\n      \"/bin/sh\",\n      \"-c\",\n      \"#(nop) ADD file:b21f345b5228b34cf0cf1840b6ad34f82ef8a67dcca48579cb4e850b61210ac2 in ./ \"\n    ],\n    \"Image\": \"sha256:46707487451662e1e73783dbc15652f47aa970d670097c3ba5d3a8b258217695\",\n    \"Volumes\": null,\n    \"WorkingDir\": \"\",\n    \"Entrypoint\": null,\n    \"OnBuild\": null,\n    \"Labels\": {\n    }\n  },\n  \"created\": \"2026-06-15T11:34:56.576176011Z\",\n  \"docker_version\": \"17.06.1-ce-rc1\",\n  \"history\": [\n    {\n      \"created\": \"2026-06-15T11:34:51.570414484Z\",\n      \"created_by\": \"/bin/sh -c #(nop) ADD file:390bb274680b554bff52c464573e152bb99affac2dcf15a7db920e3a19120911 in ./ \"\n    },\n    {\n      \"created\": \"2026-06-15T11:34:54.400891407Z\",\n      \"created_by\": \"/bin/sh -c #(nop) ADD file:b35aec1b4701f41f8e34c937f9a7e183789697154484a859d0c2fd5ff6421e41 in ./ \"\n    },\n    {\n      \"created\": \"2026-06-15T11:34:56.576176011Z\",\n      \"created_by\": \"/bin/sh -c #(nop) ADD file:b21f345b5228b34cf0cf1840b6ad34f82ef8a67dcca48579cb4e850b61210ac2 in ./ \"\n    }\n  ],\n  \"os\": \"linux\",\n  \"rootfs\": {\n    \"type\": \"layers\",\n    \"diff_ids\": [\n      \"sha256:19492fcceac65df11eb6cf171166925eae8ff69a398c4056fba48af07d4dff97\",\n      \"sha256:cb9e8787a9bbdaf932cff30cacdc8d14f297b9dab22dd2cc96f2401540048bb9\",\n      \"sha256:0654966eb0203f59f34b66d77b99bedfa8c87094532ce4e6d0ece3ac317dfaf3\"\n    ]\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
