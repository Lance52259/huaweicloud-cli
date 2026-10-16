# AddRegistry

新增镜像仓库。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/registries`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --api_version
    required    string    body    **参数解释**：
    镜像仓接口版本
    **约束限制**：
    不涉及
    **取值范围**：
      - V1：V1版本。
      - V2：V2版本。
    
    **默认取值**：
    不涉及
  --connect_cluster_id
    required    string    body    **参数解释**：
    承载集群id。请选择一个已接入HSS的集群作为承载集群，镜像同步组件和扫描组件会以任务的方式运行在您所选的集群上，来帮助主机安全获取您的镜像数据和扫描镜像安全风险。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-64位
    
    **默认取值**：
    不涉及
  --get_scan_image_channel
    required    string    body    **参数解释**：
    获取扫描组件的方式
    **约束限制**：
    不涉及
    **取值范围**：
    - Swr：访问swr获取扫描组件。
    - Other：手动上传扫描组件到承载集群。选择此方式，需要调用接口/v5/{project_id}/image/registries/image-upload-command 获取扫描组件镜像上传指令。
    
    **默认取值**：
    不涉及
  --protocol
    required    string    body    **参数解释**：
    协议类型
    **约束限制**：
    不涉及
    **取值范围**：
      - http：http协议。
      - https：https协议。
    
    **默认取值**：
    不涉及
  --registry_addr
    required    string    body    **参数解释**：
    镜像仓地址
    **约束限制**：
    网址/IP:端口。如：myharbor.com。
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    不涉及
  --registry_name
    required    string    body    **参数解释**：
    仓库名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --registry_password
    required    string    body    **参数解释**：
    用于登录镜像仓的密码。仅用于访问镜像仓，HSS服务不会存储您的镜像仓密码。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    
    **默认取值**：
    不涉及
  --registry_type
    required    string    body    **参数解释**：
    镜像仓类型
    **约束限制**：
    不涉及
    **取值范围**：
      - Harbor：Harbor镜像仓。
      - Jfrog：Jfrog镜像仓。
    
    **默认取值**：
    不涉及
  --registry_username
    required    string    body    **参数解释**：
    用于登录镜像仓的用户名。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    
    **默认取值**：
    不涉及
  --namespace
    optional    string    body    **参数解释**：
    镜像仓项目,用来指定扫描组件要上传到的镜像仓目录。get_scan_image_channel为Other时需要填写。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS AddRegistry --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddRegistry --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "connect_cluster_id": "value",
    "get_scan_image_channel": "value",
    "namespace": "value",
    "protocol": "value",
    "registry_addr": "value",
    "registry_name": "value",
    "registry_password": "value",
    "registry_type": "value",
    "registry_username": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
