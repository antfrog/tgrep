set showtabline=2 laststatus=2 undolevels=-1

let rows = max(map(getbufinfo({"bufloaded": 1}), "v:val.linecount"))

windo setlocal wrap nolinebreak nofoldenable number cursorline | let b:source_lines = getline(1, "$")

function! HighlightQuery()
  " Match in the buffer encoding, preserving file line endings for pattern anchors.
  let text = copy(b:source_lines)
  if &endofline | call add(text, "") | endif
  if &fileformat == "dos"
    call map(text, {i, s -> i < len(text) - 1 ? s . "\r" : s})
  endif
  let bom = &bomb ? nr2char(0xfeff) : ""
  let text[0] = bom . text[0]
  let hits = systemlist('"$TGREP_SCRIPT_PATH" --_positions "$TGREP_QUERY"', text)
  if v:shell_error | return | endif
  let positions = []
  for hit in hits
    let [lnum, col, length] = map(split(hit), 'str2nr(v:val)')
    if lnum == 1 | let col -= strlen(bom) | endif
    let endcol = min([col + length, strlen(b:source_lines[lnum - 1]) + 1])
    let col = max([1, col])
    if col < endcol
      call add(positions, [lnum, col, endcol - col])
    endif
  endfor
  " Older Vim versions accept up to eight positions per match.
  for i in range(0, len(positions) - 1, 8)
    call matchaddpos("TgrepMatch", positions[i : i + 7])
  endfor
endfunction
highlight TgrepMatch term=reverse cterm=bold ctermfg=Black ctermbg=Yellow gui=bold guifg=Black guibg=Gold
windo call HighlightQuery()

function! MeasureWrap()
  let &l:numberwidth = max([4, strlen(g:rows) + 1])
  let info = getwininfo(win_getid())[0]
  let w:columns = max([1, info.width - info.textoff])
  let w:cells = map(copy(b:source_lines), "strdisplaywidth(v:val)")
  let w:cells += repeat([0], g:rows - len(w:cells))
  let w:continuations = map(copy(w:cells), "(max([1, v:val]) - 1) / w:columns")
endfunction
function! SetViewLines(lines)
  let view = winsaveview()
  setlocal modifiable noreadonly
  call setline(1, a:lines)
  if line("$") > len(a:lines)
    call deletebufline(bufnr(), len(a:lines) + 1, "$")
  endif
  setlocal nomodified nomodifiable readonly
  call winrestview(view)
endfunction
function! PadWrap()
  let other = getwinvar(3 - winnr(), "continuations")
  let lines = b:source_lines + repeat([""], g:rows - len(b:source_lines))
  for i in range(len(lines))
    if other[i] > w:continuations[i]
      let lines[i] .= repeat(" ", other[i] * w:columns + 1 - w:cells[i])
    endif
  endfor
  call SetViewLines(lines)
endfunction
function! AlignWrap()
  for pane in [1, 2]
    call win_execute(win_getid(pane), "call MeasureWrap()")
  endfor
  for pane in [1, 2]
    call win_execute(win_getid(pane), "call PadWrap()")
  endfor
endfunction

wincmd t

function! MirrorView()
  let other = winnr() == 1 ? 2 : 1
  call win_execute(win_getid(other), "call winrestview(" . string(winsaveview()) . ")")
endfunction
function! SetScrollMode(linked)
  let g:linked_scroll = a:linked
  if a:linked
    let &tabline = " Linked · s to unlink · ↑/↓ PgUp/PgDn · Esc to return"
    call AlignWrap()
    call MirrorView()
  else
    let &tabline = " Independent · s to link · ←/→ select pane · Esc to return"
    for pane in [1, 2]
      call win_execute(win_getid(pane), "call SetViewLines(b:source_lines)")
    endfor
  endif
endfunction
call SetScrollMode(1)
autocmd VimEnter,CursorMoved,WinScrolled * if g:linked_scroll | call MirrorView() | endif
autocmd VimResized * if g:linked_scroll | call AlignWrap() | call MirrorView() | endif

nnoremap <silent> s :call SetScrollMode(!g:linked_scroll)<CR>
nnoremap <Left> <C-W>h
nnoremap <Right> <C-W>l
nnoremap <Up> gk
nnoremap <Down> gj
nnoremap <Esc> :qa!<CR>
