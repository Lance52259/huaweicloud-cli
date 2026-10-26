# UpdateEndpoint

修改Endpoint

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`PUT /v1/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_id
    required    string    path    Endpoint的ID
  --workspace_id
    required    string    path    Workspace的ID
  --cap.cap_id
    optional    string    body    CapId，32~36位的英文、数字、短横组合
  --cap.version_id
    optional    string    body    CapVersionId，32~36位的英文、数字、短横组合
  --description
    optional    string    body    描述信息
  --name
    optional    string    body    一个Endpoint名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  --ray_resource.head_node_resource.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --ray_resource.work_node_resources.[N].name
    optional    string    body    资源配置名称
  --ray_resource.work_node_resources.[N].resource.max
    optional    integer    body    最大数
  --ray_resource.work_node_resources.[N].resource.min
    optional    integer    body    最小数
  --ray_resource.work_node_resources.[N].resource.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
  --reserved_resource.apu.max_num
    optional    integer    body    最大资源量，不填默认为预热资源量，即不使用弹性资源
  --reserved_resource.apu.spec_code
    optional    string    body    资源规格编码,从查询规格列表ListSpecs接口获取
  --reserved_resource.apu.warm_up_num
    optional    integer    body    预热资源量
  --reserved_resource.dpu.max_num
    optional    integer    body    最大资源量，不填默认为预热资源量，即不使用弹性资源
  --reserved_resource.dpu.spec_code
    optional    string    body    资源规格编码,从查询规格列表ListSpecs接口获取
  --reserved_resource.dpu.warm_up_num
    optional    integer    body    预热资源量
  --reserved_resource.mu.max
    optional    integer    body    最大数
  --reserved_resource.mu.min
    optional    integer    body    最小数
  --reserved_resource.mu.spec_code
    optional    string    body    资源规格，从规格列表查询获取。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric UpdateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric UpdateEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cap": {
      "cap_id": "value",
      "version_id": "value"
    },
    "description": "value",
    "name": "value",
    "ray_resource": {
      "head_node_resource": {
        "spec_code": "value"
      },
      "work_node_resources": [
        {
          "name": "value",
          "resource": {
            "max": 1,
            "min": 1,
            "spec_code": "value"
          }
        }
      ]
    },
    "reserved_resource": {
      "apu": {
        "max_num": 1,
        "spec_code": "value",
        "warm_up_num": 1
      },
      "dpu": {
        "max_num": 1,
        "spec_code": "value",
        "warm_up_num": 1
      },
      "mu": {
        "max": 1,
        "min": 1,
        "spec_code": "value"
      }
    }
  },
  "path": {
    "endpoint_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric UpdateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
