# ParseDrugReceptorInfo

受体信息解析，如果有多个受体蛋白则只处理第一个，如果一个受体蛋白里结合了多个配体，则最多只处理前10个

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/receptor/info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --add_hydrogen
    optional    boolean    body    增加氢原子
  --data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ParseDrugReceptorInfo/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ParseDrugReceptorInfo/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_hydrogen": true,
    "data": "raw_data",
    "format": "PDB",
    "source": "EXTRANET",
    "url": "https://files.rcsb.org/download/1TQN.pdb"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ParseDrugReceptorInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  residues.[N].chain
    string    氨基酸残基或者配体链的名称
  residues.[N].name
    string    氨基酸残基或者配体名称
  residues.[N].id
    integer    氨基酸残基或者配体的序列ID
  ligands.[N].index
    integer    配体索引（从0起编号）
  ligands.[N].name
    string    配体名称，即配体所在的残基表示
  ligands.[N].success
    boolean    解析是否成功
  ligands.[N].smiles
    string    分子SMILES表达式
  ligands.[N].formula
    string    配体分子的化学式
  ligands.[N].structure.format
    string    配体格式，即文件后缀名
  ligands.[N].structure.compressed
    boolean    是否压缩
  ligands.[N].structure.data
    string    结构数据，如压缩则需要解码、解压处理（ASCII Encode -> Base64 Decode -> GZip Inflate -> UTF-8 Decode）以得到原始字符串；如未压缩则为原始字符串
  ligands.[N].bounding_box.center.[N]
    array<number>    口袋中心坐标；x, y, z轴的坐标
  ligands.[N].bounding_box.size.[N]
    array<number>    口袋尺寸大小；x, y, z轴的大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ligands": [
    {
      "bounding_box": {
        "center": [
          0
        ],
        "size": [
          0
        ]
      },
      "formula": "C6H6",
      "index": 0,
      "name": "GLY:A:222",
      "smiles": "CC",
      "structure": {
        "compressed": true,
        "data": "string",
        "format": "MOL2"
      },
      "success": true
    }
  ],
  "residues": [
    {
      "chain": "A",
      "residue_id": 122,
      "residue_name": "SER"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
