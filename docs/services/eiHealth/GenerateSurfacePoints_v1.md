# GenerateSurfacePoints

根据表面离散点坐标集生成可渲染的文件内容

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/surface-points`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID。
  --x_coord_list.[N]
    required    array<number>    body    x坐标集
  --y_coord_list.[N]
    required    array<number>    body    y坐标集
  --z_coord_list.[N]
    required    array<number>    body    z坐标集
```

## 请求示例

1. 执行 `hcloud eiHealth GenerateSurfacePoints/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth GenerateSurfacePoints/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "x_coord_list": [
      {}
    ],
    "y_coord_list": [
      {}
    ],
    "z_coord_list": [
      {}
    ]
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth GenerateSurfacePoints/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"ATOM      1  H   UNK X   1    25.6832614.2765035.85524\nATOM      2  H   UNK X   1    48.8256029.921632.635054\nATOM      3  H   UNK X   1    30.3003147.8117043.76887\nATOM      4  H   UNK X   1    33.9991343.3179329.87190\nATOM      5  H   UNK X   1    8.32594730.4173222.69595\nATOM      6  H   UNK X   1    43.2972922.363610.997845\nATOM      7  H   UNK X   1    48.2033511.4456930.39213\nATOM      8  H   UNK X   1    47.1369030.1526120.76086\nATOM      9  H   UNK X   1    8.18054139.089091.179204\nATOM     10  H   UNK X   1    34.2400436.849482.367979\nATOM     11  H   UNK X   1    34.7073824.577241.094519\nATOM     12  H   UNK X   1    9.17813040.0974720.49336\nATOM     13  H   UNK X   1    35.6577641.6438416.73472\nATOM     14  H   UNK X   1    12.7789236.2953716.31348"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
