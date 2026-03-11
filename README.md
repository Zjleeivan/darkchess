# 中国象棋暗棋游戏 (Dark Chess)

<p align="center">
  <img src="font/chess.png" alt="暗棋游戏图标" width="200" height="200">
</p>

<p align="center">
  <strong>一个使用Go语言编写的中国象棋暗棋游戏，具有智能AI对战功能</strong>
</p>

<p align="center">
  <a href="#特性">特性</a> •
  <a href="#截图">截图</a> •
  <a href="#快速开始">快速开始</a> •
  <a href="#游戏规则">游戏规则</a> •
  <a href="#项目结构">项目结构</a> •
  <a href="#构建说明">构建说明</a> •
  <a href="#贡献">贡献</a> •
  <a href="#许可证">许可证</a>
</p>

## 🎮 特性

### 🎯 核心功能
- **完整的暗棋规则**：支持中国象棋暗棋的所有规则
- **智能AI系统**：5个难度级别，使用Alpha-Beta剪枝搜索算法
- **多种游戏模式**：
  - 暗棋模式（默认）
  - 明棋模式（所有棋子翻开）
  - 防守模式（AI占领D1位置获胜）
- **图形界面**：使用Ebiten游戏引擎，支持中文显示
- **性能优化**：多线程AI计算，惰性渲染，着色器加速

### 🛠️ 技术特点
- **跨平台**：支持Windows 32/64位系统
- **模块化设计**：清晰的代码结构，易于维护和扩展
- **调试工具**：支持游戏状态保存/加载，AI调试输出
- **防多开**：防止游戏多个实例同时运行

### 🎨 界面特性
- 中文菜单系统
- 鼠标操作支持
- 棋子高亮显示
- 被吃棋子统计
- 回合提示信息

## 📸 截图

> *游戏主界面截图*

```
[游戏界面示意图]
┌─────────────────────────────────────────────────────────────┐
│ 游戏  选项  帮助                                            │
├─────────────────────────────────────────────────────────────┤
│  	  1   2   3   4   5   6   7   8                           │
│   ┌───┬───┬───┬───┬───┬───┬───┬───┐                         │
│ A │   │   │   │   │   │   │   │   │                         │
│   ├───┼───┼───┼───┼───┼───┼───┼───┤                         │
│ B │   │   │   │   │   │   │   │   │                         │
│   ├───┼───┼───┼───┼───┼───┼───┼───┤                         │
│ C │   │   │   │   │   │   │   │   │                         │
│   ├───┼───┼───┼───┼───┼───┼───┼───┤                         │
│ D │   │   │   │   │   │   │   │   │                         │
│   └───┴───┴───┴───┴───┴───┴───┴───┘                         │
│                                                             │
│ 玩家回合                                                    │
│ 玩家[红] AI[黑]                                             │
└─────────────────────────────────────────────────────────────┘
```

## 🚀 快速开始

### 系统要求
- **操作系统**: Windows 7/8/10/11 (32位或64位)
- **内存**: 至少512MB RAM
- **显卡**: 支持OpenGL 2.0或更高版本

### 下载与运行

#### 方法一：直接下载可执行文件
1. 前往 [Releases](https://github.com/zjleeivan/darkchess/releases) 页面
2. 下载最新版本的 `darkchess.exe`
3. 双击运行即可开始游戏

#### 方法二：从源代码构建
```bash
# 克隆仓库
git clone https://github.com/zjleeivan/darkchess.git
cd darkchess

# 安装Go语言环境（需要Go 1.20或更高版本）
# 从 https://golang.org/dl/ 下载并安装

# 构建项目
go build -ldflags="-s -w -H=windowsgui" -o darkchess.exe

# 运行游戏
darkchess.exe
```

#### 方法三：使用构建脚本
```bash
# 32位版本
build32.bat

# 64位版本
build.bat
```

## 🎲 游戏规则

### 基本规则
1. **棋盘**: 4行×8列的棋盘，共32个位置
2. **棋子**: 红黑双方各16个棋子，包括：
   - 帅/将 (1个)
   - 仕/士 (2个)
   - 相/象 (2个)
   - 车 (2个)
   - 马 (2个)
   - 炮 (2个)
   - 兵/卒 (5个)

3. **棋子等级**（从高到低）：
   ```
   帅/将 (7) > 仕/士 (6) > 相/象 (5) > 车 (4) > 马 (3) > 炮 (2) > 兵/卒 (1)
   ```

### 特殊规则
1. **吃子规则**：
   - 高级棋子可以吃同级或低级棋子
   - 兵可以吃帅（特殊规则）
   - 帅不能吃兵
   - 炮只能隔一个棋子吃子

2. **暗棋规则**：
   - 棋子初始背面朝上
   - 玩家可以翻开任意未翻开的棋子
   - 第一次翻开棋子确定玩家颜色

3. **胜利条件**：
   - 吃掉对方所有棋子
   - 对方无合法行动
   - 防守模式：AI占领D1位置

### 操作说明
- **鼠标左键**: 选择棋子、移动棋子、翻开棋子
- **R键**: 重新开始游戏
- **Ctrl+S**: 保存当前游戏状态（调试模式）
- **ESC键**: 退出游戏

## 📁 项目结构

```
darkchess/
├── main.go                    # 程序入口，防多开功能
├── game/                      # 游戏核心逻辑
│   ├── game.go               # 游戏主循环
│   ├── board.go              # 棋盘逻辑
│   ├── state.go              # 游戏状态管理
│   ├── renderer.go           # 渲染器
│   ├── menu.go               # 菜单系统
│   ├── circle.go             # 圆形绘制（着色器）
│   ├── constants.go          # 常量定义
│   └── file_operations.go    # 文件操作
├── shared/                    # 共享模块
│   ├── piece.go              # 棋子定义
│   └── types.go              # 类型定义
├── ai_v6/                     # AI v6（最新）
│   └── ai_decision_v6.go     # Alpha-Beta搜索AI
├── font/                      # 字体资源
│   ├── ch.ttf                # 中文字体
│   ├── chess.png             # 游戏图标
│   └── chess.ico             # Windows图标
├── res/                       # Windows资源
├── build.bat                  # 构建脚本
├── build32.bat                # 32位构建脚本
├── go.mod                     # Go模块文件
├── go.sum                     # 依赖校验
└── README.md                  # 本文件
```

## 🔧 构建说明

### 依赖项
```go
// go.mod 中的主要依赖
github.com/hajimehoshi/ebiten/v2 v2.5.0  // 游戏引擎
github.com/golang/freetype v0.0.0-20170609003504-e2365dfdc4a0  // 字体渲染
golang.org/x/image v0.6.0                // 图像处理
golang.org/x/sys v0.6.0                  // 系统调用
```

### 构建选项

#### 标准构建（64位）
```bash
go build -ldflags="-s -w -H=windowsgui" -o darkchess.exe
```

#### 32位构建
```bash
set GOOS=windows
set GOARCH=386
set CGO_ENABLED=0
go build -ldflags="-s -w -H=windowsgui" -o darkchess.exe
```


### 版本信息
项目包含Windows版本信息资源，可以在可执行文件属性中查看：
- 文件版本：1.0.0.0
- 产品名称：暗棋
- 版权信息：© 2026 leeivan
- 公司名称：leeivan@163.com

## 🤖 AI系统

### AI版本演进
- **v1**: 基础AI，基于简单评分系统
- **v5**: 多线程AI，支持并行计算
- **v6**: 最新版本，使用Alpha-Beta剪枝搜索，包含位置权重和灵活性评估

### AI特性
1. **难度级别**：1-5级，搜索深度从2到10层
2. **搜索算法**：Alpha-Beta剪枝优化
3. **多线程**：支持并行评估翻牌位置
4. **认输逻辑**：在劣势明显时主动认输
5. **防死棋**：避免重复走同一位置

### 估值函数
AI使用综合估值函数，包括：
- **子力价值**：棋子基础分值
- **位置价值**：中心位置权重更高
- **灵活性价值**：棋子可移动位置数量
- **将帅保护**：将帅在安全位置有加成

## 🎯 开发指南

### 代码风格
- 使用Go语言标准命名规范
- 函数和变量使用英文命名
- 关键逻辑添加中文注释
- 模块化设计，高内聚低耦合

### 扩展建议
1. **添加新功能**：
   - 网络对战模式
   - 回放功能
   - 更多AI算法
   - 主题切换

2. **性能优化**：
   - 进一步优化渲染性能
   - 改进AI搜索效率
   - 减少内存占用

3. **平台扩展**：
   - 支持macOS和Linux
   - 移动端适配
   - Web版本

### 调试技巧
1. **启用调试模式**：
   - 在 `game/state.go` 中设置 `BoardDebug = true`
   - 使用Ctrl+S保存游戏状态
   - 查看控制台调试输出

2. **AI调试**：
   - 在 `ai_v6/ai_decision_v6.go` 中设置 `AI_DECISION_DEBUG = true`
   - 查看AI决策过程和耗时

## 🤝 贡献

欢迎贡献代码、报告问题或提出建议！

### 贡献流程
1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

### 报告问题
请在 [Issues](https://github.com/zjleeivan/darkchess/issues) 页面报告bug或提出功能建议，包括：
- 问题描述
- 复现步骤
- 期望行为
- 实际行为
- 截图（如果适用）

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

- 感谢 [Ebiten](https://ebiten.org/) 游戏引擎
- 感谢所有贡献者和测试者
- 感谢中国象棋文化的传承者

## 📞 联系方式

- 项目主页：https://github.com/zjleeivan/darkchess
- 问题反馈：https://github.com/zjleeivan/darkchess/issues
- 邮箱：leeivan@163.com

---

<p align="center">
  如果喜欢这个项目，请给它一个 ⭐️！
</p>

<p align="center">
  <sub>使用 ❤️ 和 Go 语言构建</sub>
</p> 
