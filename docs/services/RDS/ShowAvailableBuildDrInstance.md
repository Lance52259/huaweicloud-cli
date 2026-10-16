# ShowAvailableBuildDrInstance

查询可用于搭建容灾的主实例或灾备实例。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/disaster-recovery-instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --type
    required    string    query    要查询的实例类型
    master：主实例。
    slave：灾备实例。
```

## 请求示例

```bash
hcloud RDS ShowAvailableBuildDrInstance --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "instance_id": "fab4e3df67c24aa0a5b41bc2bcb41918in03",
      "instance_name": "rds-test1"
    },
    {
      "instance_id": "b5e2c7fcef8b4c2f8fd8d80d73344756in03",
      "instance_name": "rds-test2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
