# ShowMultiCloudClusterImageCommand

获取多云集群的上传镜像指令。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/multi-cloud/image-upload-command`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_repo
    required    string    query    镜像仓地址
  --organization
    required    string    query    组织名称
  --password
    required    string    query    密码
  --username
    required    string    query    用户名
  --plug_type
    optional    string    query    **参数解释**:
    插件类型
    **约束限制**:
    不涉及
    **取值范围**:
    - docker: docker插件镜像
    - agent: hostguard镜像
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowMultiCloudClusterImageCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowMultiCloudClusterImageCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_repo": "value",
    "organization": "value",
    "password": "value",
    "plug_type": "value",
    "username": "value"
  }
}
```

```bash
hcloud HSS ShowMultiCloudClusterImageCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_command
    string    上传镜像指令
  secret_command
    string    安装凭证指令
  images_download_url
    string    镜像下载链接
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_command": "unzip hss-images.zip \u0026\u0026 docker load \u003c anp-agent-arm64.tar.gz \u0026\u0026\\\r\ndocker login -u nhhh -p agent@2023 hub.docker.com \u0026\u0026\\\r\ndocker load \u003c anp-agent-x86_64.tar.gz \u0026\u0026\\\r\ndocker tag proxy-agent:0.0.27-x86_64 hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 \u0026\u0026\\\r\ndocker tag proxy-agent:0.0.27-aarch64 hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 \u0026\u0026\\\r\ndocker manifest create --insecure hub.docker.com/ywk-test/anp-agent:${anp-version} hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 --amend \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/anp-agent:${anp-version} hub.docker.com/ywk-test/anp-agent:${anp-version}.x86_64 --os linux --arch amd64 \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/anp-agent:${anp-version} hub.docker.com/ywk-test/anp-agent:${anp-version}.arm64 --os linux --arch arm64 \u0026\u0026\\\r\ndocker manifest push --insecure hub.docker.com/ywk-test/anp-agent:${anp-version} \u0026\u0026\\\r\ndocker load \u003c hostguard-image-3.2.12.aarch64.tar.gz \u0026\u0026\\\r\ndocker load \u003c hostguard-image-3.2.12.x86_64.tar.gz \u0026\u0026\\\r\ndocker tag registry-cbu.huawei.com/scc_hss_container/hostguard:3.2.12.x86_64 hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 \u0026\u0026\\\r\ndocker tag registry-cbu.huawei.com/scc_hss_container/hostguard:3.2.12.aarch64 hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 \u0026\u0026\\\r\ndocker push hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 \u0026\u0026\\\r\ndocker manifest create --insecure hub.docker.com/ywk-test/hostguard:3.2.12 hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 --amend \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/hostguard:3.2.12 hub.docker.com/ywk-test/hostguard:3.2.12.x86_64 --os linux --arch amd64 \u0026\u0026\\\r\ndocker manifest annotate hub.docker.com/ywk-test/hostguard:3.2.12 hub.docker.com/ywk-test/hostguard:3.2.12.aarch64 --os linux --arch arm64 \u0026\u0026\\\r\ndocker manifest push --insecure hub.docker.com/ywk-test/hostguard:3.2.12",
  "images_download_url": "https://100.93.1.146:10180/package/rule/anpAgent/hss-images.zip",
  "secret_command": "kubectl --namespace hss create secret docker-registry hss-regcred --docker-server=hub.docker.com --docker-username=nhhh --docker-password=agent@2023"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
