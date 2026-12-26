"""窗口标题栏与对话导航。"""
from PyQt6.QtCore import QSize, Qt
from PyQt6.QtWidgets import (
    QFrame, QHBoxLayout, QLabel, QListWidget, QListWidgetItem, QMainWindow,
    QPushButton, QVBoxLayout, QWidget,
)


class TitleBar(QFrame):
    """自定义标题栏：logo + 标题 + 窗口控制"""

    def __init__(self, window: QMainWindow):
        super().__init__(window)
        self.setObjectName("titlebar")
        self.setFixedHeight(44)
        self._window = window
        self._drag_pos = None
        self._setup_ui()

    def _setup_ui(self):
        layout = QHBoxLayout(self)
        layout.setContentsMargins(14, 0, 10, 0)
        layout.setSpacing(10)

        logo = QLabel("文")
        logo.setObjectName("titlebar_logo")
        logo.setFixedSize(20, 20)
        logo.setAlignment(Qt.AlignmentFlag.AlignCenter)
        layout.addWidget(logo)

        title = QLabel("文献检索需求翻译 Agent")
        title.setObjectName("titlebar_title")
        layout.addWidget(title)

        layout.addStretch(1)

        self.min_btn = self._make_win_btn("─", "win_btn", self._window.showMinimized)
        self.max_btn = self._make_win_btn("□", "win_btn", self._toggle_maximize)
        self.close_btn = self._make_win_btn("✕", "win_close", self._window.close)
        for btn in (self.min_btn, self.max_btn, self.close_btn):
            layout.addWidget(btn)

    def _make_win_btn(self, text: str, name: str, slot):
        btn = QPushButton(text)
        btn.setObjectName(name)
        btn.setCursor(Qt.CursorShape.PointingHandCursor)
        btn.setFocusPolicy(Qt.FocusPolicy.NoFocus)
        btn.clicked.connect(slot)
        return btn

    def _toggle_maximize(self):
        if self._window.isMaximized():
            self._window.showNormal()
        else:
            self._window.showMaximized()

    def mouseDoubleClickEvent(self, event):
        if event.button() == Qt.MouseButton.LeftButton:
            self._toggle_maximize()

    def mousePressEvent(self, event):
        if event.button() == Qt.MouseButton.LeftButton:
            self._drag_pos = event.globalPosition().toPoint()

    def mouseMoveEvent(self, event):
        if event.buttons() == Qt.MouseButton.LeftButton and self._drag_pos is not None:
            if self._window.isMaximized():
                return
            delta = event.globalPosition().toPoint() - self._drag_pos
            self._window.move(self._window.pos() + delta)
            self._drag_pos = event.globalPosition().toPoint()


class ConversationRow(QWidget):
    """对话历史单行：标题 + 悬停删除按钮

    点 ✕ 只发出删除请求，真正的二次确认交给 ConfirmDialog 弹窗完成——
    确认要「看得见、躲不开」，行内小字容易被连着点过去。
    """

    def __init__(self, conv_id: str, title: str, on_delete, parent=None):
        super().__init__(parent)
        self.conv_id = conv_id
        self._on_delete = on_delete
        self.setCursor(Qt.CursorShape.PointingHandCursor)

        nl = QHBoxLayout(self)
        nl.setContentsMargins(12, 0, 6, 0)
        nl.setSpacing(2)

        self.label = QLabel(title)
        self.label.setObjectName("conv_row_label")
        self.label.setToolTip(title)
        nl.addWidget(self.label, 1)

        self.del_btn = QPushButton("✕")
        self.del_btn.setObjectName("conv_del_btn")
        self.del_btn.setFixedSize(22, 22)
        self.del_btn.setCursor(Qt.CursorShape.PointingHandCursor)
        self.del_btn.setFocusPolicy(Qt.FocusPolicy.NoFocus)
        self.del_btn.setToolTip("删除对话")
        self.del_btn.hide()
        self.del_btn.clicked.connect(lambda: self._on_delete(self.conv_id))
        nl.addWidget(self.del_btn)

    # ---------------------------------------------------------- 交互

    def enterEvent(self, event):
        self.del_btn.show()
        super().enterEvent(event)

    def leaveEvent(self, event):
        self.del_btn.hide()
        super().leaveEvent(event)

    def set_selected(self, selected: bool):
        self.label.setProperty("selected", "true" if selected else "false")
        self.label.style().unpolish(self.label)
        self.label.style().polish(self.label)


class Sidebar(QWidget):
    """侧边栏：新建对话 + 对话历史 + 设置"""

    def __init__(self, parent=None):
        super().__init__(parent)
        self.setObjectName("sidebar")
        self.setFixedWidth(250)

        self.new_chat_clicked = None
        self.conversation_selected = None
        self.settings_clicked = None
        self.delete_requested = None

        self._setup_ui()

    def _setup_ui(self):
        layout = QVBoxLayout(self)
        layout.setContentsMargins(12, 12, 12, 10)
        layout.setSpacing(0)

        new_btn = QPushButton("＋  新建对话")
        new_btn.setObjectName("new_chat_btn")
        new_btn.setCursor(Qt.CursorShape.PointingHandCursor)
        new_btn.clicked.connect(self._on_new_chat)
        layout.addWidget(new_btn)

        layout.addSpacing(18)

        section = QLabel("对话历史")
        section.setObjectName("section_title")
        layout.addWidget(section)
        layout.addSpacing(6)

        self.conv_list = QListWidget()
        self.conv_list.setObjectName("conv_list")
        self.conv_list.setFrameShape(QFrame.Shape.NoFrame)
        self.conv_list.setHorizontalScrollBarPolicy(Qt.ScrollBarPolicy.ScrollBarAlwaysOff)
        self.conv_list.currentRowChanged.connect(self._on_conv_selected)
        layout.addWidget(self.conv_list, 1)

        footer = QFrame()
        footer.setObjectName("sidebar_footer")
        fl = QVBoxLayout(footer)
        fl.setContentsMargins(0, 8, 0, 0)

        settings_btn = QPushButton("设置")
        settings_btn.setObjectName("footer_btn")
        settings_btn.setCursor(Qt.CursorShape.PointingHandCursor)
        settings_btn.clicked.connect(self._on_settings)
        fl.addWidget(settings_btn)

        layout.addWidget(footer)

    def _on_new_chat(self):
        if self.new_chat_clicked:
            self.new_chat_clicked()

    def _on_conv_selected(self, row):
        self._refresh_selection()
        if row >= 0 and self.conversation_selected:
            item = self.conv_list.item(row)
            conv_id = item.data(Qt.ItemDataRole.UserRole)
            if conv_id:
                self.conversation_selected(conv_id)

    def _on_settings(self):
        if self.settings_clicked:
            self.settings_clicked()

    def _refresh_selection(self):
        for i in range(self.conv_list.count()):
            item = self.conv_list.item(i)
            row = self.conv_list.itemWidget(item)
            if isinstance(row, ConversationRow):
                row.set_selected(item.isSelected())

    def update_conversations(self, conversations: dict, current_id: str):
        # 保存并恢复原来的阻塞状态：外面可能已经在批量改列表，
        # 这里无条件解阻塞会让「选中项变化」中途回调重建，删一行变删两行
        was_blocked = self.conv_list.blockSignals(True)
        try:
            self.conv_list.clear()
            for conv_id, conv in sorted(
                conversations.items(),
                key=lambda x: x[1].get("timestamp", ""),
                reverse=True,
            ):
                title = conv.get("title", "新对话")
                item = QListWidgetItem()
                item.setSizeHint(QSize(0, 34))
                item.setData(Qt.ItemDataRole.UserRole, conv_id)
                self.conv_list.addItem(item)
                self.conv_list.setItemWidget(
                    item, ConversationRow(conv_id, title, self._on_delete)
                )
                if conv_id == current_id:
                    self.conv_list.setCurrentItem(item)
            self._refresh_selection()
        finally:
            self.conv_list.blockSignals(was_blocked)

    def remove_conversation(self, conv_id: str):
        """只摘掉一行，不重建整个列表——删除要即时可见"""
        was_blocked = self.conv_list.blockSignals(True)
        try:
            for i in range(self.conv_list.count()):
                item = self.conv_list.item(i)
                if item.data(Qt.ItemDataRole.UserRole) == conv_id:
                    widget = self.conv_list.itemWidget(item)
                    self.conv_list.takeItem(i)
                    if widget is not None:
                        widget.deleteLater()
                    break
        finally:
            self.conv_list.blockSignals(was_blocked)

    def _on_delete(self, conv_id: str):
        if self.delete_requested:
            self.delete_requested(conv_id)
