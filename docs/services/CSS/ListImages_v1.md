# ListImages

该接口用于获取当前集群的可升级目标镜像ID。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/target/{{upgrade_type}}/images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    待升级的集群的ID。
  --upgrade_type
    required    string    path    升级目标版本类型：
    - same：相同版本。
    - cross： 跨版本。
  --limit
    optional    string    query    指定查询个数，默认值为10。
  --offset
    optional    string    query    指定查询起始值，默认值为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSS ListImages/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS ListImages/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "upgrade_type": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS ListImages/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  needUploadUpgradePlugin
    boolean    是否需要上传升级后版本的插件。
  imageInfoList.[N].id
    string    可以升级的目标镜像ID。
  imageInfoList.[N].displayName
    string    可以升级的目标镜像名称。
  imageInfoList.[N].imageDesc
    string    镜像描述信息。
  imageInfoList.[N].datastoreType
    string    镜像引擎类型。
  imageInfoList.[N].datastoreVersion
    string    镜像引擎版本。
  imageInfoList.[N].priority
    integer    优先级。
  totalSize
    integer    目标镜像数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
