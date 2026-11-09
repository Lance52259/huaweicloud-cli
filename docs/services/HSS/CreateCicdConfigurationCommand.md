# CreateCicdConfigurationCommand

生成cicd接入配置命令。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/cicd/configurations/create-command`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --cicd_id
    required    string    body    **参数解释**：
    cicd标识
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --iac_scan_info.configuration_mode
    optional    string    body    **参数解释**:
    配置方式
    **约束限制**:
    不涉及
    **取值范围**:
    - local_directory：本地目录。
    - remote_address：https远程地址。
    - git_repository_address：git仓库地址。
    
    **默认取值**:
    不涉及
  --iac_scan_info.path
    optional    string    body    **参数解释**:
    配置文件路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符取值1-256
    **默认取值**:
    不涉及
  --image_name
    optional    string    body    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.image_name
    optional    string    body    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.image_version
    optional    string    body    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.is_blocking
    optional    boolean    body    **参数解释**:
    流水线是否阻断
    **约束限制**:
    不涉及
    **取值范围**:
      - true：流水线被阻断。
      - false：流水线未阻断。
    
    **默认取值**:
    不涉及
  --image_scan_info.login_password
    optional    string    body    **参数解释**:
    镜像仓登录密码
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.login_user_name
    optional    string    body    **参数解释**:
    镜像仓登录用户名
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.namespace
    optional    string    body    **参数解释**:
    组织名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.pipeline_type
    optional    string    body    **参数解释**:
    流水线类型
    **约束限制**:
    不涉及
    **取值范围**:
    - jenkins：Jenkins流水线。
    - codearts：CodeArts流水线。
    
    **默认取值**:
    不涉及
  --image_scan_info.repository_address
    optional    string    body    **参数解释**:
    镜像仓地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_scan_info.scan_type
    optional    string    body    **参数解释**:
    扫描类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local_image：本地镜像，镜像扫描参数。
    - remote_image：远程镜像仓，镜像扫描参数。
    
    **默认取值**:
    不涉及
  --image_version
    optional    string    body    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --is_blocking
    optional    boolean    body    **参数解释**:
    流水线是否阻断
    **约束限制**:
    不涉及
    **取值范围**:
      - true：流水线被阻断。
      - false：流水线未阻断。
    
    **默认取值**:
    不涉及
  --is_iac_scan
    optional    boolean    body    **参数解释**:
    是否进行iac扫描
    **约束限制**:
    不涉及
    **取值范围**:
      - true：iac扫描。
      - false：不进行iac扫描。
    
    **默认取值**:
    不涉及
  --is_image_scan
    optional    boolean    body    **参数解释**:
    是否进行镜像扫描
    **约束限制**:
    不涉及
    **取值范围**:
      - true：镜像扫描。
      - false：不进行镜像扫描。
    
    **默认取值**:
    不涉及
  --login_password
    optional    string    body    **参数解释**:
    镜像仓登录密码
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --login_user_name
    optional    string    body    **参数解释**:
    镜像仓登录用户名
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --namespace
    optional    string    body    **参数解释**:
    组织名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --repository_address
    optional    string    body    **参数解释**:
    镜像仓地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --scan_type
    optional    string    body    **参数解释**：
    扫描类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local_image：本地镜像，镜像扫描参数
    - remote_image：远程镜像仓，镜像扫描参数
    - local_directory：本地目录，iac扫描参数
    - remote_address：https远程地址
    - git_repository_address：git仓库地址
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateCicdConfigurationCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateCicdConfigurationCommand --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cicd_id": "abc",
    "iac_scan_info": {
      "configuration_mode": "local_directory",
      "path": "abc"
    },
    "image_name": "busybox",
    "image_scan_info": {
      "image_name": "abc",
      "image_version": "abc",
      "is_blocking": true,
      "login_password": "abc123",
      "login_user_name": "user",
      "namespace": "namespacexx",
      "pipeline_type": "jenkins",
      "repository_address": "myharbor",
      "scan_type": "local_image"
    },
    "image_version": "v2",
    "is_blocking": true,
    "is_iac_scan": true,
    "is_image_scan": true,
    "login_password": "abc123",
    "login_user_name": "user",
    "namespace": "organization",
    "repository_address": "myharbor",
    "scan_type": "local_image"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateCicdConfigurationCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cicd_command
    string    **参数解释**：
    cicd接入配置命令
    **取值范围**：
    字符长度1-1024位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cicd_command": "docker load xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
