# SetRedisPitrPolicy

设置Redis恢复到指定时间点策略。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --enabled
    required    boolean    body    **参数解释：**
    标识Redis实例是否开启指定时间点恢复。
    **取值范围：**
    - “true”，表示实例开启Redis指定时间点恢复功能。
    - “false”，表示实例不启用Redis指定时间点恢复功能。
  --interval
    optional    integer    body    **参数解释：**
    数据备份的时间间隔，该数据备份控制redis实例可恢复时间点的间隔，默认值为 20分钟。
    例如，当interval 为20min时，可恢复时间点的间隔为20min，其interval约小，对性能影响越大，存储空间膨胀约明显。
    **取值范围：**
    5～120  单位：分钟
  --keep_days
    optional    integer    body    **参数解释：**
    指定已生成的备份文件可以保存的天数，默认值为 1 天。
    **取值范围：**
    1～7  单位：天
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforNoSQL SetRedisPitrPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL SetRedisPitrPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enabled": true,
    "interval": 0,
    "keep_days": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforNoSQL SetRedisPitrPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
