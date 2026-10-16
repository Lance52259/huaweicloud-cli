# UpdateWorkspaceQuotas

修改工作空间配额。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
  --quotas.[N].quota
    required    integer    body    要修改的配额值。配额值为正整数或-1，-1代表不限制配额。配额值范围不能超过配额的最大值与最小值。可通过调用查询工作空间配额接口查询配额的最大值。
  --quotas.[N].resource
    required    string    body    资源标识。
```

## 请求示例

```bash
hcloud ModelArts UpdateWorkspaceQuotas --cli-profile=profileName --project_id=value --workspace_id=value --quotas.[N].quota=1 --quotas.[N].resource=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].max_quota
    integer    配额允许设置的最大值。
  quotas.[N].update_time
    integer    最后修改时间，UTC。如用户未修改过该资源配额,则该值默认为该工作空间的创建时间。
  quotas.[N].resource
    string    资源的唯一标识。
  quotas.[N].quota
    integer    当前配额值。配额值为-1代表不限制配额。
  quotas.[N].min_quota
    integer    配额允许设置的最小值。
  quotas.[N].name_cn
    string    配额名称[（中文）](tag:hc,hk)。
  quotas.[N].unit_cn
    string    数量单位[（中文）](tag:hc,hk)。
  quotas.[N].name_en
    string    工作空间ID，系统生成的32位UUID，不带橫线。默认的工作空间id为'0'。
  quotas.[N].unit_en
    string    数量单位(英文)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "max_quota": 60000,
      "min_quota": -1,
      "name_cn": "自动学习（图像分类、物体检测、声音分类）训练时长",
      "name_en": "ExeML training duration (image classification, object detection, and sound classification)",
      "quota": 20,
      "resource": "exemlProject.gpu_duration",
      "unit_cn": "分钟",
      "unit_en": "minute",
      "update_time": 1574339372000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
