# ShowQuota

查询IEF服务下的资源配额

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --types
    optional    string    query    查询配额的资源类型，支持填写：
    - edge_node: 边缘节点
    - node_cert: 边缘节点证书
    - edge_group: 边缘节点组
    - group_cert: 边缘节点组证书
    - application: 应用模板
    - deployment: 容器应用
    - device_template: 终端设备模板
    - device: 终端设备
    - app_version: 应用模板的版本
    - tag: 标签 
    - configmap: 配置项
    - secret: 密钥
    - ief_instance: 铂金版实例
    - service: 服务网格
    - gateway: 服务网关
```

## 请求示例

```bash
hcloud IEF ShowQuota --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].used
    integer    已创建的资源个数
  quotas.resources.[N].min
    integer    最少可创建的资源个数
  quotas.resources.[N].max
    integer    最多可创建的资源个数
  quotas.resources.[N].quota
    integer    资源配额限制
  quotas.resources.[N].project_id
    string    项目ID
  quotas.resources.[N].type
    string    查询配额的资源类型，支持填写：
    - edge_node: 边缘节点
    - node_cert: 边缘节点证书
    - edge_group: 边缘节点组
    - group_cert: 边缘节点组证书
    - application: 应用模板
    - deployment: 容器应用
    - device_template: 终端设备模板
    - device: 终端设备
    - app_version: 应用模板的版本
    - tag: 标签 
    - configmap: 配置项
    - secret: 密钥
    - ief_instance: 铂金版实例
    - service: 服务网格
    - gateway: 服务网关
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1000000,
        "min": -1,
        "project_id": "xxx",
        "quota": 50,
        "type": "edge_node",
        "used": 7
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
