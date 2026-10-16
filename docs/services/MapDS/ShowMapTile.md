# ShowMapTile

该接口用于获取地图瓦片。

- 云服务：MapDS（MapDS）
- 接口版本：v1
- 请求方式：`GET /v1/map/tile/{{z}}/{{x}}/{{y}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x
    required    integer    path    缩放网格上的 X 坐标。 值必须在 [0, 2的z次方-1] 范围内。
  --y
    required    integer    path    缩放网格上的 Y 坐标。 值必须在 [0, 2的z次方-1] 范围内。
  --z
    required    integer    path    缩放级别，取值范围[0~20]。
```

## 请求示例

```bash
hcloud MapDS ShowMapTile --cli-profile=profileName --x=1 --y=1 --z=1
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
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
