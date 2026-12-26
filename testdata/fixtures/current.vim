" A comment on the first line
let s:config = {
      \ 'a': 1,
      "\ a comment between continuation lines
      \ 'b': 2,
      \ }

function! s:choose(flag) abort
  let l:list = [
        \ 1,
        "\ a comment between continuation lines
        \ 2,
        \ ]

  " a comment inside a function
  if a:flag
    return l:list[0]
  endif
  return get(
        \ l:list,
        \ 1,
        \ )
endfunction

function! s:unused() abort
  return 0
endfunction

call s:choose(v:true)
call s:choose(v:true)
for s:i in range(100000)
  let s:last = s:i
endfor
if exists('s:never')
  let s:skipped = 1
endif
