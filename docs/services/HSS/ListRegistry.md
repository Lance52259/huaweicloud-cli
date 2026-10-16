# ListRegistry

获取镜像仓列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/registries`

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
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --registry_addr
    optional    string    query    **参数解释**:
    镜像仓地址
    **取值范围**:
    字符长度1-256位
  --registry_id
    optional    string    query    **参数解释**:
    仓库ID
    **取值范围**:
    字符长度1-64位
  --registry_name
    optional    string    query    **参数解释**:
    仓库名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --registry_type
    optional    string    query    **参数解释**:
    镜像仓类型，不传默认返回所有类型。如果要查询多个类型，可以使用逗号分隔。
    **取值范围**:
    - Harbor harbor
    - Jfrog jfrog
    - SwrPrivate swr私有
    - SwrShared  swr共享
    - SwrEnterprise  swr企业
    - Other  其他仓库
  --status
    optional    string    query    **参数解释**：
    接入状态
    **约束限制**：
    不涉及
    **取值范围**：
    - success：接入成功
    - fail：接入异常
    - accessing：接入中
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListRegistry --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRegistry --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "registry_addr": "value",
    "registry_id": "value",
    "registry_name": "value",
    "registry_type": "value",
    "status": "value"
  }
}
```

```bash
hcloud HSS ListRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].id
    string    **参数解释**:
    镜像仓ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].registry_name
    string    **参数解释**:
    仓库名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].registry_type
    string    **参数解释**:
    镜像仓类型
    **取值范围**:
    - Harbor harbor仓库
    - Jfrog jfrog仓库
    - SwrPrivate swr私有
    - SwrShared  swr共享
    - SwrEnterprise  swr企业
    - Other  其他仓库
  data_list.[N].api_version
    string    **参数解释**：
    镜像仓接口版本
    **取值范围**：
      - V1：V1版本
      - V2：V2版本
  data_list.[N].protocol
    string    **参数解释**：
    协议类型
    **取值范围**：
      - http：http协议
      - https：https协议
  data_list.[N].registry_addr
    string    **参数解释**：
    镜像仓地址
    **取值范围**：
    字符长度1-256位
  data_list.[N].registry_username
    string    **参数解释**：
    用于登录镜像仓的用户名。
    **取值范围**：
    字符长度1-128位
  data_list.[N].namespace
    string    **参数解释**：
    镜像仓项目,用来指定扫描组件要上传到的镜像仓目录。get_scan_image_channel为Other时返回此值。
    **取值范围**：
    字符长度1-128位
  data_list.[N].connect_cluster_id
    string    **参数解释**：
    承载集群id
    **取值范围**：
    字符长度1-64位
  data_list.[N].get_scan_image_channel
    string    **参数解释**：
    获取扫描组件的方式
    **取值范围**：
    - Swr：访问swr获取扫描组件
    - Other：手动上传扫描组件到承载集群。
  data_list.[N].status
    string    **参数解释**：
    接入状态
    **取值范围**：
    - success：接入成功
    - fail：接入异常
    - accessing：接入中
  data_list.[N].fail_reason
    string    **参数解释**:
    失败原因
    **取值范围**:
    - CREATE_JOB_FAILED：集群接入状态异常，请检查集群接入状态。
    - REQUEST_API_ERROR：网络不通，访问镜像仓失败。请检查承载集群是否能正常访问镜像仓 ，或前往三方镜像仓页面重新接入。
    - SERVER_ERROR：系统内部错误，请稍后重试。
  data_list.[N].images_num
    integer    **参数解释**：
    镜像数量
    **取值范围**：
    0-20000
  data_list.[N].latest_sync_time
    integer    **参数解释**：
    最近同步时间，时间单位 毫秒（ms）
    **取值范围**：
    0-9223372036854775807
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    0-100
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "api_version": "V1",
      "connect_cluster_id": "db69f3e6-887f-11ef-9825-0255ac1001b6",
      "fail_reason": "REQUEST_API_ERROR",
      "get_scan_image_channel": "Swr",
      "id": "ad7552e3-1eb7-475a-b5a4-3d28262b855e",
      "images_num": 0,
      "latest_sync_time": 1736925890944,
      "protocol": "http",
      "registry_addr": "100.85.219.197:8082",
      "registry_name": "0109test",
      "registry_type": "Jfrog",
      "registry_username": "admin",
      "status": "fail"
    }
  ],
  "total_num": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
